package dictionary

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Definition struct {
	Word         string
	Meaning      string
	PartOfSpeech string
	Article      string
}

type Dictionary interface {
	Lookup(ctx context.Context, word string) (*Definition, error)
}

type DwdsDictionary struct {
}

type DWDSWordEntry struct {
	PartOfSpeech string `json:"wortart"`
	Input        string `json:"input"`
	URL          string `json:"url"`
	Lemma        string `json:"lemma"`
}

type DWDSClient struct {
	client *http.Client
}

func NewDWDSClient() *DWDSClient {
	return &DWDSClient{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

var ErrNotFound = errors.New("dictionary entry not found")

func (d *DWDSClient) FetchEntry(
	ctx context.Context,
	url string,
) (*goquery.Document, error) {
	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("DWDS returned HTTP %d", res.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(res.Body)
	if err != nil {
		return nil, fmt.Errorf("parse DWDS HTML: %w", err)
	}
	return doc, nil
}

func (dict DwdsDictionary) Lookup(ctx context.Context, word string) (*Definition, error) {
	resp, err := http.Get("https://www.dwds.de/api/wb/snippet?q=" + word)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	bodyStr := string(body)
	if bodyStr == "[]" {
		return nil, ErrNotFound
	}
	var entries []DWDSWordEntry
	err = json.Unmarshal(body, &entries)
	if err != nil {
		return nil, fmt.Errorf("decode DWDS response: %w", err)
	}

	client := DWDSClient{}
	scrappedBody, err := client.FetchEntry(ctx, entries[0].URL)
	if err != nil {
		return nil, fmt.Errorf("fetch DWDS entry: %w", err)
	}

	meaning := scrappedBody.Find(".dwdswb-definition").Eq(0).Text()
	lemma := scrappedBody.Find(".dwdswb-ft-lemmaansatz").Eq(0).Text()
	var article string
	fmt.Println("Lemma:", lemma)
	if strings.Contains(lemma, ", ") {
		article = strings.Split(lemma, ", ")[1]
	}
	fmt.Println("Article:", article)

	definition := &Definition{
		Word:         word,
		Meaning:      meaning,
		PartOfSpeech: entries[0].PartOfSpeech,
		Article:      article,
	}
	return definition, nil
}

func RetrieveDefinition(ctx context.Context, dict Dictionary, word string) (*Definition, error) {
	return dict.Lookup(ctx, word)
}
