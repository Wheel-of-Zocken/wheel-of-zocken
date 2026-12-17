package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type limits struct {
	Paused, Auto bool
	Down, Up     int
	Priority     string
}
type transferMeter struct {
	samples                   atomic.Pointer[[][2]int64]
	disk, rate, upload, saved atomic.Int64
	peers                     atomic.Pointer[map[string]int64]
	writing                   atomic.Int64
	extraction                atomic.Pointer[launchTrace]
}

func (c *Client) measure(ctx context.Context) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	start := time.Now()
	var previous, previousSent, disk int64
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		metrics, _ := prometheus.DefaultGatherer.Gather()
		peers := map[string]int64{}
		var total, sent int64
		for _, m := range metrics {
			if m.GetName() == "syncthing_protocol_sent_bytes_total" {
				for _, point := range m.Metric {
					sent += int64(point.GetCounter().GetValue())
				}
				continue
			}
			if m.GetName() != "syncthing_protocol_recv_bytes_total" {
				continue
			}
			for _, point := range m.Metric {
				for _, l := range point.Label {
					if l.GetName() == "device" {
						n := int64(point.GetCounter().GetValue())
						peers[l.GetValue()] = n
						total += n
					}
				}
			}
		}
		elapsed := time.Since(start).Seconds()
		written := c.meter.disk.Load()
		c.meter.writing.Store(int64(float64(written-disk) / elapsed))
		c.meter.rate.Store(max(0, int64(float64(total-previous)/elapsed)))
		c.meter.upload.Store(max(0, int64(float64(sent-previousSent)/elapsed)))
		previousSent = sent
		var history [][2]int64
		if prev := c.meter.samples.Load(); prev != nil {
			history = append(history, (*prev)[max(0, len(*prev)-79):]...)
		}
		history = append(history, [2]int64{c.meter.rate.Load(), c.meter.writing.Load()})
		c.meter.samples.Store(&history)
		c.meter.peers.Store(&peers)
		previous, disk, start = total, written, time.Now()
	}
}
func (c *Client) limitMatch(active bool) {
	p := c.internet
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.matching != active {
		p.matching = active
		if p.settings.Limits.Auto {
			p.engine.lastErr = p.apply()
		}
	}
}
func (a *App) partyLocal(m *http.ServeMux) {
	m.HandleFunc("POST /downloads", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Set *limits }
		if err := readBody(w, r, &in); err != nil {
			respond(w, nil, err)
			return
		}
		c := a.client
		p := a.internet
		p.mu.Lock()
		defer p.mu.Unlock()
		if x := in.Set; x != nil {
			if min(x.Down, x.Up) < 0 || max(x.Down, x.Up) > 1000000 || len(x.Priority) > 128 {
				respond(w, nil, errors.New("Ungültiges Limit"))
				return
			}
			p.settings.Limits = *x
			if err := p.save(); err != nil {
				respond(w, nil, err)
				return
			}
		}
		var preload []shareProgress
		for _, share := range p.settings.Shares {
			if share.Mode == "receiveonly" {
				preload = append(preload, p.progress(share))
			}
		}
		c.mu.RLock()
		defer c.mu.RUnlock()
		respond(w, map[string]any{"Samples": c.meter.samples.Load(), "Preload": preload, "Extraction": c.meter.extraction.Load().snapshot(), "Settings": p.settings.Limits, "Match": p.matching, "Status": c.status, "Network": c.meter.rate.Load(), "Upload": c.meter.upload.Load(), "Disk": c.meter.writing.Load(), "Saved": c.meter.saved.Load(), "Peers": c.meter.peers.Load(), "Platform": runtime.GOOS}, nil)
	})
	m.HandleFunc("POST /backup", a.backup)
	m.HandleFunc("POST /studio", a.studio)
}

// Request a small batch of selected files ahead of the normal folder queue
// over the existing BEP connections. Leave in-flight pulls to Syncthing.
// Hash the entire ciphertext before admitting a block to the shared folder.
func (p *preshare) boost(folder string, ids []string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	share, ok := p.lan[folder]
	if !ok || share.Mode != "receiveonly" || p.settings.Limits.Paused || p.engine.app == nil || p.engine.app.Internals == nil {
		return
	}
	model := p.engine.app.Internals
	active, _, _, err := model.NeedFolderFiles(folder, 1, 128)
	if err != nil {
		return
	}
	skip := map[string]bool{}
	for _, f := range active {
		skip[f.Name] = true
	}
	var queue []string
	dir := p.folder(share)
	for _, id := range ids {
		if !validID(id) || skip[id] {
			continue
		}
		if _, err := os.Lstat(filepath.Join(dir, id)); !os.IsNotExist(err) {
			continue
		}
		queue = append(queue, id)
		if len(queue) == 8 {
			break
		}
	}
	if len(queue) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	var wg sync.WaitGroup
	done := make(chan string, len(queue))
	for _, id := range queue {
		wg.Go(func() {
			file, ok, err := model.GlobalFileInfo(folder, id)
			if err != nil || !ok || file.Size <= 0 || file.Size > chunkSize+64 || len(file.Blocks) > 64 {
				return
			}
			var b []byte
			for i, block := range file.Blocks {
				if block.Offset != int64(len(b)) || block.Size < 1 || block.Size > int(file.Size)-len(b) {
					return
				}
				peers, err := model.BlockAvailability(folder, file, block)
				if err != nil || len(peers) == 0 {
					return
				}
				peer := peers[0]
				data, err := model.DownloadBlock(ctx, peer.ID, folder, id, i, block, peer.FromTemporary)
				if err != nil || len(data) != block.Size {
					return
				}
				b = append(b, data...)
			}
			if hash(b) != id {
				return
			}
			path := filepath.Join(dir, id)
			if _, err := os.Lstat(path); !os.IsNotExist(err) {
				return
			}
			if atomicFile(path, func(f *os.File) error { _, err := f.Write(b); return err }) == nil {
				done <- id
			}
		})
	}
	wg.Wait()
	close(done)
	var files []string
	for id := range done {
		files = append(files, id)
	}
	if len(files) > 0 {
		_ = model.ScanFolderSubdirs(folder, files)
	}
}
