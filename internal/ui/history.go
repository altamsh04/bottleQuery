package ui

type historyEntry struct {
	query  string
	result string
	isErr  bool
}

type history struct {
	entries []historyEntry
	index   int
	saved   string
}

func newHistory() history {
	return history{index: -1}
}

func (h *history) Add(query, result string, isErr bool) {
	h.entries = append(h.entries, historyEntry{
		query:  query,
		result: result,
		isErr:  isErr,
	})
	h.Reset()
}

func (h *history) Reset() {
	h.index = -1
	h.saved = ""
}

func (h *history) Len() int {
	return len(h.entries)
}

func (h *history) BrowseUp(currentInput string) (string, bool) {
	if len(h.entries) == 0 {
		return "", false
	}
	if h.index == -1 {
		h.saved = currentInput
		h.index = len(h.entries) - 1
	} else if h.index > 0 {
		h.index--
	} else {
		return h.entries[h.index].query, false
	}
	return h.entries[h.index].query, true
}

func (h *history) BrowseDown() (string, bool) {
	if h.index < 0 {
		return "", false
	}
	if h.index < len(h.entries)-1 {
		h.index++
		return h.entries[h.index].query, true
	}
	h.index = -1
	return h.saved, true
}

func (h *history) Entries() []historyEntry {
	return h.entries
}
