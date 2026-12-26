package crawler

import (
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const (
	minGroupSize = 3
	imageBonus   = 4
	menuElements = "nav, header, footer, aside"
)

var (
	nextLabels    = []string{"next", "next page", "次", "次へ", "次のページ", "›", "»", ">", "older"}
	digitPattern  = regexp.MustCompile(`\d`)
	pagingPattern = regexp.MustCompile(`(?i)(?:[?&](?:p|page|paged|pg|start|offset)=\d+|/page[-/]?\d+)`)
	trackingParam = regexp.MustCompile(`^(?:utm_\w+|gclid|fbclid|yclid|msclkid|[ls]-id)$`)
	assetPattern  = regexp.MustCompile(`(?i)\.(?:jpe?g|png|gif|webp|svg|pdf|zip|css|js|ico|mp4)$`)
)

type Links struct {
	Items []*url.URL
	Next  *url.URL
}

type linkGroup struct {
	urls   []*url.URL
	seen   map[string]bool
	images map[string]bool
	inMenu int
}

func FindLinks(page *Page, itemPattern *regexp.Regexp) (*Links, error) {
	root, err := goquery.NewDocumentFromReader(strings.NewReader(page.Body))
	if err != nil {
		return nil, err
	}
	links := &Links{Next: findNext(root, page.URL)}
	groups := map[string]*linkGroup{}
	var order []string

	root.Find("a[href]").Each(func(_ int, anchor *goquery.Selection) {
		address := resolveLink(page.URL, anchor.AttrOr("href", ""))
		if address == nil {
			return
		}
		key := "items"
		if itemPattern == nil && SiteDomain(address) == SiteDomain(page.URL) {
			key = linkTemplate(address)
		} else if itemPattern == nil || !itemPattern.MatchString(address.String()) {
			return
		}
		if groups[key] == nil {
			groups[key] = &linkGroup{seen: map[string]bool{}, images: map[string]bool{}}
			order = append(order, key)
		}
		groups[key].add(address, anchor)
	})

	if itemPattern != nil {
		if group := groups["items"]; group != nil {
			links.Items = group.urls
		}
		return links, nil
	}
	links.Items = bestGroup(groups, order)
	return links, nil
}

func ItemPattern(sample *url.URL) *regexp.Regexp {
	segments := pathSegments(sample)
	if len(segments) == 0 {
		return nil
	}
	variable := slices.ContainsFunc(segments, digitPattern.MatchString)
	for i, segment := range segments {
		if digitPattern.MatchString(segment) || !variable && i == len(segments)-1 {
			segments[i] = `[^/?#]+`
			if extension := path.Ext(segment); extension != "" {
				segments[i] += regexp.QuoteMeta(extension)
			}
			continue
		}
		segments[i] = regexp.QuoteMeta(segment)
	}
	return regexp.MustCompile(`^https?://` + regexp.QuoteMeta(sample.Host) + `/` + strings.Join(segments, "/") + `(?:/index\.\w+|/)?(?:\?.*)?$`)
}

func (g *linkGroup) add(address *url.URL, anchor *goquery.Selection) {
	key := address.String()
	if anchor.Find("img, picture").Length() > 0 {
		g.images[key] = true
	}
	if g.seen[key] {
		return
	}
	g.seen[key] = true
	g.urls = append(g.urls, address)
	if anchor.Closest(menuElements).Length() > 0 {
		g.inMenu++
	}
}

func (g *linkGroup) score() int {
	return len(g.urls) + imageBonus*len(g.images)
}

func (g *linkGroup) isMenu() bool {
	return g.inMenu*2 > len(g.urls)
}

func bestGroup(groups map[string]*linkGroup, order []string) []*url.URL {
	var best *linkGroup
	for _, key := range order {
		group := groups[key]
		if len(group.urls) >= minGroupSize && !group.isMenu() && (best == nil || group.score() > best.score()) {
			best = group
		}
	}
	if best == nil {
		return nil
	}
	return best.urls
}

func resolveLink(base *url.URL, href string) *url.URL {
	reference, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return nil
	}
	address := base.ResolveReference(reference)
	address.Fragment = ""
	dropTracking(address)
	if address.Scheme != "http" && address.Scheme != "https" {
		return nil
	}
	if address.String() == base.String() || assetPattern.MatchString(address.Path) || pagingPattern.MatchString(address.RequestURI()) {
		return nil
	}
	return address
}

func dropTracking(address *url.URL) {
	query := address.Query()
	before := len(query)
	for name := range query {
		if trackingParam.MatchString(name) {
			query.Del(name)
		}
	}
	if len(query) < before {
		address.RawQuery = query.Encode()
	}
}

func linkTemplate(address *url.URL) string {
	segments := pathSegments(address)
	for i, segment := range segments {
		if digitPattern.MatchString(segment) || i == len(segments)-1 {
			segments[i] = "*"
		}
	}
	var keys []string
	for key := range address.Query() {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return address.Host + "/" + strings.Join(segments, "/") + "?" + strings.Join(keys, "&")
}

func pathSegments(address *url.URL) []string {
	cleaned := strings.Trim(address.Path, "/")
	if name := path.Base(cleaned); strings.HasPrefix(name, "index.") {
		cleaned = strings.Trim(strings.TrimSuffix(cleaned, name), "/")
	}
	if cleaned == "" {
		return nil
	}
	return strings.Split(cleaned, "/")
}

func findNext(root *goquery.Document, base *url.URL) *url.URL {
	href := root.Find(`link[rel="next"], a[rel="next"]`).First().AttrOr("href", "")
	if href == "" {
		root.Find("a[href]").EachWithBreak(func(_ int, anchor *goquery.Selection) bool {
			label := strings.ToLower(strings.TrimSpace(anchor.Text()))
			described := strings.ToLower(anchor.AttrOr("aria-label", ""))
			if slices.Contains(nextLabels, label) || slices.Contains(nextLabels, described) {
				href = anchor.AttrOr("href", "")
			}
			return href == ""
		})
	}
	reference, err := url.Parse(strings.TrimSpace(href))
	if href == "" || err != nil {
		return nil
	}
	next := base.ResolveReference(reference)
	next.Fragment = ""
	if next.Host != base.Host || next.String() == base.String() {
		return nil
	}
	return next
}
