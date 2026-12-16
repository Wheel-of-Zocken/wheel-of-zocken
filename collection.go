package main

import (
	"errors"
	"fmt"
)

type collectionRequest struct {
	Mode, Path  string
	CatalogOnly bool
	Game        Recipe
}

func (h *Host) prepare(in collectionRequest) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if !h.editable() {
		return errors.New("Sammlung vor dem ersten Beitritt vorbereiten")
	}
	if in.Mode != "file" && in.Mode != "game" {
		return errors.New("Sammlung auswählen")
	}
	catalog := h.catalog
	h.preparing = true
	h.preparationError = ""
	go func() {
		var games []Game
		var e error
		switch in.Mode {
		case "game":
			games, e = compileWithCatalog([]Recipe{in.Game}, "", h.storage, catalog)
		case "file":
			games, e = compileCollection(in.Path, h.storage)

		}
		h.mu.Lock()
		defer h.mu.Unlock()
		if e == nil && in.CatalogOnly {
			for _, g := range games {
				for _, existing := range h.catalog {
					if g.Alias == existing.Alias {
						e = fmt.Errorf("Alias %s ist bereits in der Bibliothek", g.Alias)
						break
					}
				}
			}
		}
		if e == nil {
			e = h.saveCatalog(mergeGames(h.catalog, games))
		}
		if e == nil && !in.CatalogOnly {
			e = h.transaction(func() error { h.E.Games = games; return nil })
		}
		h.preparing = false
		if e != nil {
			h.preparationError = e.Error()
		}
	}()
	return nil
}
