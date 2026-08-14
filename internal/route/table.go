package route

type node struct {
	kids map[rune]*node
	name string
}

type Table struct{ root *node }

func New() *Table { return &Table{} }

func (t *Table) Insert(pattern, name string) {
	if t.root == nil {
		t.root = &node{kids: map[rune]*node{}}
	}
	n := t.root
	for _, ch := range pattern {
		if n.kids[ch] == nil {
			n.kids[ch] = &node{kids: map[rune]*node{}}
		}
		n = n.kids[ch]
	}
	n.name = name
}

func (t *Table) Lookup(path string) (string, bool) {
	if t.root == nil {
		return "", false
	}
	n := t.root
	for _, ch := range path {
		n = n.kids[ch]
		if n == nil {
			return "", false
		}
	}
	if n.name == "" {
		return "", false
	}
	return n.name, true
}

