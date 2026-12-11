package tui

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Decsr/decsr-tui/internal/git"
)

func (m *Model) tagItems() []item {
	var out []item
	for _, t := range m.tags {
		short := t.Hash
		if len(short) > 7 {
			short = short[:7]
		}
		name, subject := oneLine(sanitizeText(t.Name)), oneLine(sanitizeText(t.Subject))
		plain := name + " " + short + " " + subject
		out = append(out, item{key: t.Name, plain: plain, styled: sYellow.Render(name) + " " + sDim.Render(short) + " " + subject})
	}
	return out
}

func (m *Model) selTag() (git.Tag, bool) {
	for _, t := range m.tags {
		if t.Name == m.branches.list.key {
			return t, true
		}
	}
	return git.Tag{}, false
}

// remoteName is the remote tag and branch deletes go to.
func (m *Model) remoteName() string {
	if rs, err := m.repo.Remotes(); err == nil && len(rs) > 0 {
		for _, r := range rs {
			if r.Name == "origin" {
				return r.Name
			}
		}
		return rs[0].Name
	}
	return "origin"
}

func (m *Model) tagsKey(k string) (tea.Cmd, bool) {
	if k == "n" {
		ref := ""
		if c, ok := m.selCommit(); ok {
			ref = c.Hash
		}
		m.popup = newInput("New tag name", "", func(name string) tea.Cmd {
			if name == "" {
				return nil
			}
			m.popup = newInput("Tag message (empty: lightweight tag)", "", func(msg string) tea.Cmd {
				return m.doRepo(func(r *git.Repo) error { return r.CreateTag(name, ref, msg) })
			})
			return nil
		})
		return nil, true
	}
	t, ok := m.selTag()
	if !ok {
		return nil, k == "d" || k == "P" || k == " " || k == "enter"
	}
	switch k {
	case "d":
		m.popup = newMenu("Delete tag "+t.Name, []menuItem{
			{"l", "Delete local tag only", func() tea.Cmd {
				return m.doRepo(func(r *git.Repo) error { return r.DeleteTag(t.Name) })
			}},
			{"r", "Delete local and remote tag", func() tea.Cmd {
				remote := m.remoteName()
				return m.startNetRepo("delete tag", func(ctx context.Context, r *git.Repo) error {
					if err := r.DeleteTag(t.Name); err != nil {
						return err
					}
					return r.DeleteRemoteTag(ctx, remote, t.Name)
				})
			}},
		})
		return nil, true
	case "P":
		remote := m.remoteName()
		return m.startNetRepo("push tag", func(ctx context.Context, r *git.Repo) error {
			return r.PushTag(ctx, remote, t.Name)
		}), true
	case " ":
		m.confirm("Checkout tag", "Check out tag "+t.Name+"?\nHEAD will be detached.", func() tea.Cmd {
			return m.doRepo(func(r *git.Repo) error { return r.Checkout(t.Name) })
		})
		return nil, true
	case "enter":
		return m.openBranchDrill(t.Name, t.Ref), true
	}
	return nil, false
}
