package shell

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"time"
)

// Achievement is one entry of a game's set, as its cabinet lists it.
type Achievement struct {
	ID     int
	Title  string
	Desc   string
	Points int
}

// achDefs turns a cabinet's achievement list (each port has its own copy of
// the type, all with the same fields) into the shell's.
func achDefs(list any) []Achievement {
	v := reflect.ValueOf(list)
	out := make([]Achievement, 0, v.Len())
	for i := 0; i < v.Len(); i++ {
		e := v.Index(i)
		out = append(out, Achievement{
			ID:     int(e.FieldByName("ID").Int()),
			Title:  e.FieldByName("Title").String(),
			Desc:   e.FieldByName("Desc").String(),
			Points: int(e.FieldByName("Points").Int()),
		})
	}
	return out
}

// achFile is the progress file every game and Arcade++ share; the format is
// the games' achieve package's.
type achFile struct {
	Disabled bool                         `json:"disabled,omitempty"`
	Games    map[string]map[string]string `json:"games"`
}

func achPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		dir = "."
	}
	return filepath.Join(dir, "monroeworld-arcadepp", "achievements.json")
}

func loadAch() achFile {
	f := achFile{Games: map[string]map[string]string{}}
	if d, err := os.ReadFile(achPath()); err == nil {
		_ = json.Unmarshal(d, &f)
	}
	if f.Games == nil {
		f.Games = map[string]map[string]string{}
	}
	return f
}

func updateAch(fn func(f *achFile)) error {
	f := loadAch()
	fn(&f)
	d, err := json.MarshalIndent(f, "", " ")
	if err != nil {
		return err
	}
	p := achPath()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, d, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// achView is one game's achievements as the menu shows them.
type achView struct {
	list               []Achievement
	got                map[int]time.Time
	n, total, pts, all int
}

func (s *Shell) achView(i int) achView {
	g := Games[i]
	if g.Achievements == nil {
		return achView{}
	}
	v := achView{list: g.Achievements(), got: map[int]time.Time{}}
	for k, t := range s.ach.Games[g.AchGame] {
		var id int
		if _, err := fmt.Sscan(k, &id); err == nil {
			tt, _ := time.Parse(time.RFC3339, t)
			v.got[id] = tt
		}
	}
	// earned first (newest first), then the rest in set order
	sort.SliceStable(v.list, func(a, b int) bool {
		ta, oka := v.got[v.list[a].ID]
		tb, okb := v.got[v.list[b].ID]
		if oka != okb {
			return oka
		}
		return oka && ta.After(tb)
	})
	for _, d := range v.list {
		v.total++
		v.all += d.Points
		if _, ok := v.got[d.ID]; ok {
			v.n++
			v.pts += d.Points
		}
	}
	return v
}
