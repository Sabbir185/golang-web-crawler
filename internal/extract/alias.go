package extract

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/width"
)

var aliasGroups = [][]string{
	{"name", "title", "productname", "producttitle", "itemname", "headline", "商品名", "品名", "名称", "製品名"},
	{"price", "currentprice", "saleprice", "sellingprice", "priceamount", "pricevalue", "offerprice", "lowprice", "minprice", "価格", "販売価格", "値段", "税込価格"},
	{"originalprice", "regularprice", "listprice", "oldprice", "highprice", "定価", "通常価格", "参考価格"},
	{"currency", "pricecurrency", "currencycode", "通貨"},
	{"sku", "productnumber", "productid", "productcode", "itemnumber", "itemcode", "articlenumber", "modelnumber", "stylecode", "mpn", "upc", "isbn", "品番", "商品番号", "型番", "商品コード"},
	{"brand", "brandname", "manufacturer", "maker", "ブランド", "メーカー"},
	{"description", "productdescription", "details", "summary", "overview", "abstract", "商品説明", "説明", "商品詳細"},
	{"image", "images", "imageurl", "imageurls", "photo", "photos", "picture", "pictures", "thumbnail", "thumbnailurl", "gallery", "画像"},
	{"url", "link", "href", "pageurl", "producturl", "producturls", "itemurl", "canonicalurl"},
	{"availability", "available", "instock", "stock", "stockstatus", "在庫", "在庫状況"},
	{"rating", "ratingvalue", "averagerating", "ratingaverage", "ratingscore", "score", "stars", "総合評価", "評価"},
	{"reviewcount", "ratingcount", "reviewscount", "numberofreviews", "totalreviews", "レビュー件数", "レビュー数"},
	{"reviews", "review", "customerreviews", "comments", "レビュー", "口コミ"},
	{"breadcrumb", "breadcrumbs", "categorypath", "itemlistelement", "パンくず"},
	{"category", "categories", "categoryname", "producttype", "genre", "section", "articlesection", "カテゴリ", "カテゴリー", "ジャンル"},
	{"color", "colour", "colorname", "色", "カラー"},
	{"sizechart", "sizetable", "sizeguide", "measurements", "sizemeasurements", "サイズ表", "サイズガイド", "実寸サイズ"},
	{"sizes", "availablesizes", "availablesize", "sizeoptions", "sizelist", "展開サイズ"},
	{"size", "sizename", "sizelabel", "サイズ"},
	{"measurement", "measurementname", "part", "dimension", "label", "部位"},
	{"order", "sizeorder", "sortorder", "position", "順番"},
	{"value", "measurementvalue", "amount", "数値"},
	{"unit", "units", "unitcode", "measurementunit", "単位"},
	{"material", "materials", "fabric", "composition", "素材", "材質"},
	{"tagline", "descriptiontitle", "subtitle", "catchcopy", "キャッチコピー"},
	{"features", "featurelist", "highlights", "bulletpoints", "itemization", "特徴"},
	{"keywords", "keyword", "tags", "tag", "kw", "キーワード", "タグ"},
	{"author", "authorname", "reviewer", "reviewername", "reviewerid", "username", "user", "nickname", "writer", "著者", "投稿者"},
	{"date", "datepublished", "publisheddate", "publishdate", "publishedat", "publicationdate", "reviewdate", "createdat", "posteddate", "発売日", "投稿日", "公開日"},
	{"text", "body", "reviewbody", "articlebody", "comment", "content", "reviewtext", "本文"},
	{"weight", "itemweight", "重量", "重さ"},
	{"chest", "bust", "chestsize", "胸囲", "バスト", "身幅", "胸回り", "胸まわり"},
	{"backlength", "bodylength", "garmentlength", "length", "着丈", "うしろ着丈", "後ろ着丈", "総丈"},
	{"sleeve", "sleevelength", "袖丈", "裄丈"},
	{"shoulder", "shoulderwidth", "肩幅"},
	{"waist", "waistsize", "ウエスト", "胴囲"},
	{"hip", "hips", "hipsize", "ヒップ"},
	{"inseam", "insideleg", "股下"},
	{"rise", "frontrise", "股上"},
	{"hem", "hemwidth", "legopening", "裾幅", "裾回り"},
	{"thigh", "thighwidth", "もも幅", "わたり幅", "わたり"},
	{"height", "身長", "高さ"},
}

var (
	aliases         = indexAliases()
	measurementKeys = []string{"chest", "backlength", "sleeve", "shoulder", "waist", "hip", "inseam", "rise", "hem", "thigh", "height"}
	genericPrefixes = []string{"product", "item", "article"}

	measurementLabel = regexp.MustCompile(`(?i)^[^\d]+(?:丈|幅|囲|回り|まわり|長さ|width|length|circumference)$`)
)

func indexAliases() map[string]string {
	index := map[string]string{}
	for _, group := range aliasGroups {
		for _, name := range group {
			index[normalize(name)] = group[0]
		}
	}
	return index
}

func canonical(name string) string {
	key := normalize(name)
	if group, known := aliases[key]; known {
		return group
	}
	for _, prefix := range genericPrefixes {
		if rest, found := strings.CutPrefix(key, prefix); found {
			if group, known := aliases[rest]; known {
				return group
			}
		}
	}
	return key
}

func normalize(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == 'ー' {
			return unicode.ToLower(r)
		}
		return -1
	}, width.Fold.String(name))
}

func isMeasurement(label string) bool {
	return slices.Contains(measurementKeys, canonical(label)) || measurementLabel.MatchString(strings.TrimSpace(label))
}
