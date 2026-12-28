package util

import "strings"

type PrefixMatch struct {
	ItemIndex int
	Score     int
}

type PrefixMatchCache struct {
	root *prefixMatchNode
}

type prefixMatchCandidate struct {
	itemIndex int
	keyword   string
}

type prefixMatchNode struct {
	children map[rune]*prefixMatchNode
	matches  []prefixMatchCandidate
	leading  []int
}

func NewPrefixMatchCache(keywords [][]string) *PrefixMatchCache {
	return NewPrefixMatchCacheWithLeading(keywords, nil)
}

func NewPrefixMatchCacheWithLeading(keywords, leadingKeywords [][]string) *PrefixMatchCache {
	cache := &PrefixMatchCache{
		root: &prefixMatchNode{children: make(map[rune]*prefixMatchNode)},
	}
	for itemIndex, itemKeywords := range keywords {
		for _, keyword := range itemKeywords {
			cache.add(keyword, itemIndex, false)
		}
	}
	for itemIndex, itemKeywords := range leadingKeywords {
		for _, keyword := range itemKeywords {
			cache.add(keyword, itemIndex, true)
		}
	}
	return cache
}

func (c *PrefixMatchCache) add(keyword string, itemIndex int, leading bool) {
	node := c.root
	for _, character := range strings.ToLower(keyword) {
		child := node.children[character]
		if child == nil {
			child = &prefixMatchNode{children: make(map[rune]*prefixMatchNode)}
			node.children[character] = child
		}
		node = child
		node.matches = append(node.matches, prefixMatchCandidate{itemIndex: itemIndex, keyword: keyword})
	}
	if leading {
		node.leading = append(node.leading, itemIndex)
	}
}

func (c *PrefixMatchCache) MatchLeading(query string) []int {
	node := c.root
	var matches []int
	for _, character := range strings.ToLower(query) {
		node = node.children[character]
		if node == nil {
			break
		}
		matches = append(matches, node.leading...)
	}
	return matches
}

func NormalizeSearchKeywords(keywords []string) []string {
	seen := make(map[string]struct{}, len(keywords))
	var normalized []string
	for _, keyword := range keywords {
		keyword = strings.TrimSpace(keyword)
		if keyword == "" {
			continue
		}
		key := strings.ToLower(keyword)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, keyword)
	}
	return normalized
}

func (c *PrefixMatchCache) Match(query string) []PrefixMatch {
	node := c.root
	for _, character := range strings.ToLower(query) {
		node = node.children[character]
		if node == nil {
			return nil
		}
	}
	matched := make(map[int]int, len(node.matches))
	order := make([]int, 0, len(node.matches))
	for _, candidate := range node.matches {
		score, ok := prefixMatchScore(query, candidate.keyword)
		if !ok {
			continue
		}
		previous, exists := matched[candidate.itemIndex]
		if !exists {
			order = append(order, candidate.itemIndex)
		}
		if !exists || score < previous {
			matched[candidate.itemIndex] = score
		}
	}
	matches := make([]PrefixMatch, 0, len(order))
	for _, itemIndex := range order {
		matches = append(matches, PrefixMatch{ItemIndex: itemIndex, Score: matched[itemIndex]})
	}
	return matches
}

func prefixMatchScore(query, keyword string) (int, bool) {
	queryRunes := []rune(query)
	keywordRunes := []rune(keyword)
	if len(queryRunes) == 0 || len(queryRunes) > len(keywordRunes) {
		return 0, false
	}
	for index, queryRune := range queryRunes {
		if !strings.EqualFold(string(queryRune), string(keywordRunes[index])) {
			return 0, false
		}
	}
	if len(queryRunes) == len(keywordRunes) {
		return 0, true
	}
	matchedPercent := len(queryRunes) * 100 / len(keywordRunes)
	return 100 - matchedPercent, true
}
