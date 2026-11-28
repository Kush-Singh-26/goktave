package server

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/Kush-Singh-26/goktave/internal/db"
	"github.com/Kush-Singh-26/goktave/internal/engine"
	"github.com/Kush-Singh-26/goktave/internal/provider"
)

type Server struct {
	eng engine.Engine
	mux *http.ServeMux
}

func New(eng engine.Engine) *Server {
	s := &Server{eng: eng, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

type stateResponse struct {
	State       string           `json:"state"`
	Track       *provider.Track  `json:"track"`
	PositionSec float64          `json:"position_sec"`
	Volume      float64          `json:"volume"`
	Queue       []provider.Track `json:"queue"`
	Liked       bool             `json:"liked"`
	Preloading  bool             `json:"preloading"`
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func ok(w http.ResponseWriter) { writeJSON(w, map[string]bool{"ok": true}) }

func (s *Server) routes() {
	s.mux.HandleFunc("GET /state", func(w http.ResponseWriter, r *http.Request) {
		t := s.eng.GetCurrentTrack()
		liked := false
		if t != nil {
			liked = s.eng.IsLiked(t.VideoID)
		}
		writeJSON(w, stateResponse{
			State:       s.eng.GetState().String(),
			Track:       t,
			PositionSec: s.eng.GetPlayPosition().Seconds(),
			Volume:      s.eng.GetVolume(),
			Queue:       s.eng.GetQueue(),
			Liked:       liked,
			Preloading:  s.eng.IsPreloading(),
		})
	})
	s.mux.HandleFunc("GET /search", func(w http.ResponseWriter, r *http.Request) {
		tracks, err := s.eng.Search(r.Context(), r.URL.Query().Get("q"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, tracks)
	})
	s.mux.HandleFunc("GET /suggestions", func(w http.ResponseWriter, r *http.Request) {
		sug, err := s.eng.GetSuggestions(r.Context(), r.URL.Query().Get("q"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, sug)
	})
	s.mux.HandleFunc("POST /play", func(w http.ResponseWriter, r *http.Request) {
		var t provider.Track
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeErr(w, err)
			return
		}
		if err := s.eng.Play(t); err != nil {
			writeErr(w, err)
			return
		}
		ok(w)
	})
	s.mux.HandleFunc("POST /queue/add", func(w http.ResponseWriter, r *http.Request) {
		var t provider.Track
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeErr(w, err)
			return
		}
		s.eng.Queue(t)
		ok(w)
	})
	s.mux.HandleFunc("POST /queue/play", func(w http.ResponseWriter, r *http.Request) {
		i, _ := strconv.Atoi(r.URL.Query().Get("index"))
		if err := s.eng.PlayFromQueue(i); err != nil {
			writeErr(w, err)
			return
		}
		ok(w)
	})
	s.mux.HandleFunc("POST /queue/remove", func(w http.ResponseWriter, r *http.Request) {
		i, _ := strconv.Atoi(r.URL.Query().Get("index"))
		s.eng.RemoveFromQueue(i)
		ok(w)
	})
	s.mux.HandleFunc("POST /queue/move", func(w http.ResponseWriter, r *http.Request) {
		f, _ := strconv.Atoi(r.URL.Query().Get("from"))
		t, _ := strconv.Atoi(r.URL.Query().Get("to"))
		s.eng.MoveInQueue(f, t)
		ok(w)
	})
	s.mux.HandleFunc("POST /queue/clear", func(w http.ResponseWriter, r *http.Request) {
		s.eng.ClearQueue()
		ok(w)
	})
	s.mux.HandleFunc("POST /queue/shuffle", func(w http.ResponseWriter, r *http.Request) {
		s.eng.Shuffle()
		ok(w)
	})
	s.mux.HandleFunc("POST /play/tracks", func(w http.ResponseWriter, r *http.Request) {
		var tracks []provider.Track
		if err := json.NewDecoder(r.Body).Decode(&tracks); err != nil {
			writeErr(w, err)
			return
		}
		if err := s.eng.PlayTracks(tracks); err != nil {
			writeErr(w, err)
			return
		}
		ok(w)
	})
	s.mux.HandleFunc("POST /next", func(w http.ResponseWriter, r *http.Request) {
		s.eng.Next(); ok(w)
	})
	s.mux.HandleFunc("POST /prev", func(w http.ResponseWriter, r *http.Request) {
		s.eng.Prev(); ok(w)
	})
	s.mux.HandleFunc("POST /stop", func(w http.ResponseWriter, r *http.Request) {
		s.eng.Stop(); ok(w)
	})
	s.mux.HandleFunc("POST /toggle-pause", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"paused": s.eng.TogglePause()})
	})
	s.mux.HandleFunc("POST /seek", func(w http.ResponseWriter, r *http.Request) {
		sec, _ := strconv.ParseFloat(r.URL.Query().Get("sec"), 64)
		if err := s.eng.Seek(time.Duration(sec * float64(time.Second))); err != nil {
			writeErr(w, err)
			return
		}
		ok(w)
	})
	s.mux.HandleFunc("POST /volume", func(w http.ResponseWriter, r *http.Request) {
		v, _ := strconv.ParseFloat(r.URL.Query().Get("v"), 64)
		s.eng.SetVolume(v)
		ok(w)
	})
	s.mux.HandleFunc("POST /like", func(w http.ResponseWriter, r *http.Request) {
		liked, err := s.eng.ToggleLike(r.URL.Query().Get("id"))
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, map[string]bool{"liked": liked})
	})
	s.mux.HandleFunc("GET /likes", func(w http.ResponseWriter, r *http.Request) {
		tracks, err := s.eng.GetLikedTracks()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, tracks)
	})
	s.mux.HandleFunc("GET /history", func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit == 0 {
			limit = 50
		}
		tracks, err := s.eng.GetHistory(limit)
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, tracks)
	})
	s.mux.HandleFunc("GET /lyrics", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"lyrics": s.eng.GetLyrics()})
	})
	s.mux.HandleFunc("POST /preload", func(w http.ResponseWriter, r *http.Request) {
		s.eng.Preload(); ok(w)
	})
	s.mux.HandleFunc("POST /download", func(w http.ResponseWriter, r *http.Request) {
		var t provider.Track
		if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
			writeErr(w, err)
			return
		}
		s.eng.DownloadTrack(t)
		ok(w)
	})
	s.mux.HandleFunc("GET /visualizer", func(w http.ResponseWriter, r *http.Request) {
		n, _ := strconv.Atoi(r.URL.Query().Get("n"))
		if n <= 0 || n > 256 {
			n = 48
		}
		writeJSON(w, s.eng.GetVisualizerBars(n))
	})
	s.mux.HandleFunc("GET /playlists", func(w http.ResponseWriter, r *http.Request) {
		pls, err := s.eng.GetPlaylists()
		if err != nil {
			writeErr(w, err)
			return
		}
		if pls == nil {
			pls = []db.Playlist{}
		}
		writeJSON(w, pls)
	})
	s.mux.HandleFunc("POST /playlists", func(w http.ResponseWriter, r *http.Request) {
		if err := s.eng.CreatePlaylist(r.URL.Query().Get("name")); err != nil {
			writeErr(w, err)
			return
		}
		ok(w)
	})
	s.mux.HandleFunc("DELETE /playlists", func(w http.ResponseWriter, r *http.Request) {
		if err := s.eng.DeletePlaylist(r.URL.Query().Get("name")); err != nil {
			writeErr(w, err)
			return
		}
		ok(w)
	})
	s.mux.HandleFunc("GET /playlist/tracks", func(w http.ResponseWriter, r *http.Request) {
		tracks, err := s.eng.GetPlaylistTracks(r.URL.Query().Get("name"))
		if err != nil {
			writeErr(w, err)
			return
		}
		if tracks == nil {
			tracks = []provider.Track{}
		}
		writeJSON(w, tracks)
	})
	s.mux.HandleFunc("POST /playlist/add", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if err := s.eng.AddTrackToPlaylist(q.Get("name"), q.Get("id")); err != nil {
			writeErr(w, err)
			return
		}
		ok(w)
	})
	s.mux.HandleFunc("POST /playlist/remove", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if err := s.eng.RemoveTrackFromPlaylist(q.Get("name"), q.Get("id")); err != nil {
			writeErr(w, err)
			return
		}
		ok(w)
	})
	s.mux.HandleFunc("POST /playlist/play", func(w http.ResponseWriter, r *http.Request) {
		if err := s.eng.PlayPlaylist(r.URL.Query().Get("name")); err != nil {
			writeErr(w, err)
			return
		}
		ok(w)
	})
}

// Listen starts the server on addr. If addr is "127.0.0.1:0", it picks a free port.
// The actual address is sent to readyCh.
func (s *Server) Listen(ctx context.Context, addr string, readyCh chan<- string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	if readyCh != nil {
		readyCh <- ln.Addr().String()
	}
	srv := &http.Server{Handler: s.mux}
	go func() {
		<-ctx.Done()
		srv.Shutdown(context.Background())
	}()
	return srv.Serve(ln)
}
