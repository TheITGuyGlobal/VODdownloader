package api

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/biskyt/voddownloader/internal/downloader"
	"github.com/biskyt/voddownloader/internal/probe"
	"github.com/biskyt/voddownloader/internal/provider"
)

// tracks lists the audio and subtitle tracks of a video. It opens the file
// in the library when there is a path. If not, it opens the stream of the
// provider, which uses a provider connection.
func (s *Server) tracks(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ProviderID int64  `json:"provider_id"`
		ID         string `json:"id"`
		SeriesID   string `json:"series_id"` // for an episode
		Path       string `json:"path"`
		Preempt    bool   `json:"preempt"`
	}
	if err := readJSON(r, &in); err != nil {
		writeErr(w, http.StatusBadRequest, err)
		return
	}
	var list []probe.Track
	var err error
	if in.Path != "" {
		path, ok := s.libraryPath(in.Path)
		if !ok {
			writeErr(w, http.StatusForbidden, errNotInLibrary)
			return
		}
		list, err = probe.File(r.Context(), path)
	} else {
		p, upstream, _, key, rerr := s.resolve(r.Context(), in.ProviderID, in.SeriesID, in.ID)
		if rerr != nil {
			serverErr(w, rerr)
			return
		}
		release, busy, aerr := s.DL.AcquireStream(key, p, in.Preempt)
		if errors.Is(aerr, downloader.ErrBusy) {
			writeBusy(w, busy)
			return
		}
		if aerr != nil {
			serverErr(w, aerr)
			return
		}
		defer release()
		ua := p.UserAgent
		if ua == "" {
			ua = provider.DefaultUserAgent
		}
		list, err = probe.URL(r.Context(), upstream, ua)
		if err != nil && r.Context().Err() == nil {
			// The provider can still count a connection that just closed.
			slog.Debug("track check failed, trying again", "err", redactErr(err, p))
			select {
			case <-time.After(2 * time.Second):
				list, err = probe.URL(r.Context(), upstream, ua)
			case <-r.Context().Done():
			}
		}
	}
	if r.Context().Err() != nil {
		return
	}
	if err != nil {
		writeErr(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, map[string]any{"tracks": list})
}
