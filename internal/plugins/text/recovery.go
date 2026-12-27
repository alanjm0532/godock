package text

import (
	"errors"
	"io/fs"
	"log"
	"slices"
	"sync"
	"time"

	"github.com/egoist/mygo/ui/richtext"
)

const autosavePeriod = time.Second

type recoveryFile struct {
	text   richtext.Text
	remove bool
}

type recoveryFiles interface {
	WriteFile(string, []byte) error
	Remove(string) error
}

// recoveryState is the only state shared by the UI and the saver. Its
// snapshots contain values, never tabs, documents, signals or windows.
type recoveryState struct {
	mu      sync.Mutex
	pending map[string]recoveryFile
	current settings
	ready   settings
	dirty   bool
}

// restore runs during settings loading, before the saver starts.
func (s *recoveryState) restore(value settings, dirty bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.current, s.ready, s.dirty = value, value, dirty
}

// publish keeps metadata and a tab's creation/deletion in the same batch.
func (s *recoveryState) publish(value settings, path string, file recoveryFile) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current.Selected != value.Selected || !slices.Equal(s.current.Tabs, value.Tabs) {
		s.current = value
		s.dirty = true
	}
	if path != "" {
		s.queueLocked(path, file)
	}
}

func (s *recoveryState) queue(path string, file recoveryFile) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queueLocked(path, file)
}

func (s *recoveryState) queueLocked(path string, file recoveryFile) {
	if s.pending == nil {
		s.pending = make(map[string]recoveryFile)
	}
	// The newest edit or deletion supersedes earlier queued work.
	s.pending[path] = file
}

// settingsData exposes metadata only after its recovery files are written.
// It is safe for the host's background save callback to call this method.
func (s *recoveryState) settingsData() settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	value := s.ready
	value.Tabs = slices.Clone(value.Tabs)
	return value
}

func (s *recoveryState) run(files recoveryFiles, save func(), stop, wake <-chan struct{}) {
	ticker := time.NewTicker(autosavePeriod)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.flush(files, save)
		case <-wake:
			s.flush(files, save)
		case <-stop:
			s.flush(files, save)
			return
		}
	}
}

// flush has one consumer: the saver, or the final drain after it stops.
// File I/O and the host callback always run without holding mu.
func (s *recoveryState) flush(files recoveryFiles, save func()) {
	s.mu.Lock()
	writes, snapshot, dirty := s.pending, s.current, s.dirty
	s.pending = nil
	if save != nil {
		s.dirty = false
	}
	s.mu.Unlock()

	failed := false
	for path, file := range writes {
		err := saveRecoveryFile(files, path, file)
		if err == nil {
			continue
		}
		log.Printf("update text recovery file %s: %v", path, err)
		failed = true
		s.mu.Lock()
		// An edit or deletion queued during I/O takes precedence over a retry.
		if _, newer := s.pending[path]; !newer {
			if s.pending == nil {
				s.pending = make(map[string]recoveryFile)
			}
			s.pending[path] = file
		}
		s.mu.Unlock()
	}
	if failed {
		s.mu.Lock()
		s.dirty = s.dirty || dirty
		s.mu.Unlock()
		return
	}

	s.mu.Lock()
	s.ready = snapshot
	s.mu.Unlock()
	if dirty && save != nil {
		save()
	}
}

func saveRecoveryFile(files recoveryFiles, path string, file recoveryFile) error {
	if file.remove {
		err := files.Remove(path)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	data, err := file.text.MarshalJSON()
	if err != nil {
		return err
	}
	return files.WriteFile(path, data)
}
