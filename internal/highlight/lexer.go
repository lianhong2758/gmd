package highlight

import (
	"strings"
	"sync"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

const (
	maxLexers        = 256
	maxLanguageBytes = 256
)

// LexerCache shares Chroma lookups, including misses, across one renderer's layouts.
// LexerCache 在同一渲染器的多次排版间复用 Chroma 查询结果，包括未匹配的语言。
type LexerCache struct {
	mu      sync.RWMutex
	entries map[string]func() chroma.Lexer
}

func (c *LexerCache) Get(lang string) chroma.Lexer {
	if len(lang) > maxLanguageBytes {
		return lexers.Get(lang)
	}
	c.mu.RLock()
	lookup := c.entries[lang]
	c.mu.RUnlock()
	if lookup != nil {
		return lookup()
	}

	// Coalesce concurrent misses without holding the lock during Chroma's search.
	// 合并同名语言的并发查询，执行 Chroma 查找时不持有缓存锁。
	c.mu.Lock()
	lookup = c.entries[lang]
	if lookup == nil && len(c.entries) < maxLexers {
		if c.entries == nil {
			c.entries = make(map[string]func() chroma.Lexer)
		}
		key := strings.Clone(lang)
		lookup = sync.OnceValue(func() chroma.Lexer { return lexers.Get(key) })
		c.entries[key] = lookup
	}
	c.mu.Unlock()
	if lookup == nil {
		return lexers.Get(lang)
	}
	return lookup()
}
