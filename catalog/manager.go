package catalog

import (
	"fmt"
	"strings"
)

// Manager is the high-level API used by CLI.
type Manager struct {
	Paths Paths
}

// NewManager resolves paths from localStore (config.LocalStore).
func NewManager(localStore string) (*Manager, error) {
	p, err := ResolvePaths(localStore)
	if err != nil {
		return nil, err
	}
	return &Manager{Paths: p}, nil
}

// Settings loads catalog settings.
func (m *Manager) Settings() (Settings, error) {
	return LoadSettings(m.Paths)
}

// SetOfficialEnabled toggles official catalog.
func (m *Manager) SetOfficialEnabled(on bool) error {
	s, err := LoadSettings(m.Paths)
	if err != nil {
		return err
	}
	s.OfficialEnabled = on
	return SaveSettings(m.Paths, s)
}

// SetPersonalEnabled toggles personal catalog.
func (m *Manager) SetPersonalEnabled(on bool) error {
	s, err := LoadSettings(m.Paths)
	if err != nil {
		return err
	}
	s.PersonalEnabled = on
	return SaveSettings(m.Paths, s)
}

// SetRemoteEnabled toggles a remote by id.
func (m *Manager) SetRemoteEnabled(id string, on bool) error {
	s, err := LoadSettings(m.Paths)
	if err != nil {
		return err
	}
	id = sanitizeID(id)
	for i := range s.Remotes {
		if s.Remotes[i].ID == id {
			s.Remotes[i].Enabled = on
			return SaveSettings(m.Paths, s)
		}
	}
	return fmt.Errorf("remote catalog %q not found", id)
}

// Enable is a unified enable for official|personal|<remote-id>.
func (m *Manager) Enable(target string) error {
	switch strings.ToLower(strings.TrimSpace(target)) {
	case IDOfficial, "offical": // typo guard
		return m.SetOfficialEnabled(true)
	case IDPersonal:
		return m.SetPersonalEnabled(true)
	default:
		return m.SetRemoteEnabled(target, true)
	}
}

// Disable is a unified disable.
func (m *Manager) Disable(target string) error {
	switch strings.ToLower(strings.TrimSpace(target)) {
	case IDOfficial:
		return m.SetOfficialEnabled(false)
	case IDPersonal:
		return m.SetPersonalEnabled(false)
	default:
		return m.SetRemoteEnabled(target, false)
	}
}

// ListStatus returns human-readable rows for catalog list.
type StatusRow struct {
	Source  string // official | personal | remote
	ID      string
	Name    string
	Apps    int
	Enabled bool
	Origin  string
}

// Status builds list rows. officialCount < 0 means unknown.
func (m *Manager) Status() ([]StatusRow, error) {
	return m.StatusWithOfficialCount(-1)
}

// StatusWithOfficialCount is Status with a known official app count.
func (m *Manager) StatusWithOfficialCount(officialCount int) ([]StatusRow, error) {
	s, err := LoadSettings(m.Paths)
	if err != nil {
		return nil, err
	}
	var rows []StatusRow

	rows = append(rows, StatusRow{
		Source:  IDOfficial,
		ID:      IDOfficial,
		Name:    "AppImage catalog",
		Apps:    officialCount,
		Enabled: s.OfficialEnabled,
		Origin:  "configured mirror (appman config)",
	})

	doc, err := LoadPersonal(m.Paths)
	if err != nil {
		return nil, err
	}
	rows = append(rows, StatusRow{
		Source:  IDPersonal,
		ID:      IDPersonal,
		Name:    firstNonEmpty(doc.Name, "personal"),
		Apps:    len(doc.Apps),
		Enabled: s.PersonalEnabled,
		Origin:  m.Paths.PersonalFile,
	})

	for _, r := range s.Remotes {
		n := 0
		// try load cached
		cache := remoteDir(m.Paths, r.ID)
		if d, err := LoadDocumentFile(cache + "/catalog.json"); err == nil {
			n = len(d.Apps)
		}
		rows = append(rows, StatusRow{
			Source:  "remote",
			ID:      r.ID,
			Name:    firstNonEmpty(r.Name, r.ID),
			Apps:    n,
			Enabled: r.Enabled,
			Origin:  r.Origin,
		})
	}
	return rows, nil
}

// NoCatalogsMessage is shown when all catalogs are disabled.
func NoCatalogsMessage() string {
	return `No application catalogs are enabled.

   Enable one of:
     appman catalog enable official
     appman catalog enable personal
     appman catalog add <url>     # remote catalog (enabled by default)

   Or install without a catalog:
     appman install --github -f owner/repo <appname>
     appman install --from <url> --executable <appname>`
}

// MoveRemote changes priority: delta -1 = higher priority (earlier in list), +1 = lower.
func (m *Manager) MoveRemote(id string, delta int) error {
	s, err := LoadSettings(m.Paths)
	if err != nil {
		return err
	}
	id = sanitizeID(id)
	idx := -1
	for i, r := range s.Remotes {
		if r.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("remote catalog %q not found", id)
	}
	j := idx + delta
	if j < 0 || j >= len(s.Remotes) {
		return fmt.Errorf("already at the %s priority", map[bool]string{true: "highest", false: "lowest"}[delta < 0])
	}
	s.Remotes[idx], s.Remotes[j] = s.Remotes[j], s.Remotes[idx]
	return SaveSettings(m.Paths, s)
}

// SetRemotePriority moves remote to 1-based position (1 = highest among remotes).
func (m *Manager) SetRemotePriority(id string, position int) error {
	s, err := LoadSettings(m.Paths)
	if err != nil {
		return err
	}
	id = sanitizeID(id)
	idx := -1
	var item RemoteMeta
	for i, r := range s.Remotes {
		if r.ID == id {
			idx = i
			item = r
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("remote catalog %q not found", id)
	}
	if position < 1 {
		position = 1
	}
	if position > len(s.Remotes) {
		position = len(s.Remotes)
	}
	// remove
	rest := append([]RemoteMeta{}, s.Remotes[:idx]...)
	rest = append(rest, s.Remotes[idx+1:]...)
	// insert at position-1
	pos := position - 1
	out := make([]RemoteMeta, 0, len(s.Remotes))
	out = append(out, rest[:pos]...)
	out = append(out, item)
	out = append(out, rest[pos:]...)
	s.Remotes = out
	return SaveSettings(m.Paths, s)
}

// EditRemote updates name and/or origin; re-fetches if origin changes.
func (m *Manager) EditRemote(id, newName, newOrigin string) error {
	s, err := LoadSettings(m.Paths)
	if err != nil {
		return err
	}
	id = sanitizeID(id)
	for i := range s.Remotes {
		if s.Remotes[i].ID != id {
			continue
		}
		if newName != "" {
			s.Remotes[i].Name = newName
		}
		if newOrigin != "" && newOrigin != s.Remotes[i].Origin {
			s.Remotes[i].Origin = NormalizeOrigin(newOrigin)
			if err := SaveSettings(m.Paths, s); err != nil {
				return err
			}
			return UpdateRemote(m.Paths, id)
		}
		return SaveSettings(m.Paths, s)
	}
	return fmt.Errorf("remote catalog %q not found", id)
}
