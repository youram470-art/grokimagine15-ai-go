// Package grokimagine15ai exposes metadata for grokimagine15.ai.
package grokimagine15ai

// SiteInfo describes the public website and local publishing paths.
type SiteInfo struct {
	Name            string
	Domain          string
	Homepage        string
	Documentation   string
	Package         string
	Repository      string
	LocalRepository string
	ContentPath     string
	AppPath         string
	Focus           string
}

const (
	Name            = "Grok Imagine 1.5"
	Domain          = "grokimagine15.ai"
	Homepage        = "https://grokimagine15.ai"
	Documentation   = "https://grokimagine15.ai/docs"
	Package         = "grokimagine15-ai"
	Repository      = "https://github.com/youram470-art/grokimagine15-ai-go"
	LocalRepository = "/Users/mac/Documents/code/grokimagine15/grok15cf"
	ContentPath     = "content"
	AppPath         = "src/app"
	Focus           = "Grok Imagine 1.5 image generation, AI visual creation, and site publishing workflows"
)

// Hello returns a small installation check string.
func Hello() string {
	return "hello from grokimagine15.ai"
}

// GetSiteInfo returns metadata for grokimagine15.ai.
func GetSiteInfo() SiteInfo {
	return SiteInfo{
		Name:            Name,
		Domain:          Domain,
		Homepage:        Homepage,
		Documentation:   Documentation,
		Package:         Package,
		Repository:      Repository,
		LocalRepository: LocalRepository,
		ContentPath:     ContentPath,
		AppPath:         AppPath,
		Focus:           Focus,
	}
}
