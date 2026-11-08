package dictionary

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
)

type Definition struct {
	Word         string
	Meaning      string
	PartOfSpeech string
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
		return nil, fmt.Errorf("word not found: %s", word)
	}
	var entries []DWDSWordEntry
	err = json.Unmarshal(body, &entries)
	if err != nil {
		return nil, fmt.Errorf("decode DWDS response: %w", err)
	}
	println(entries[0].URL)

	client := DWDSClient{}
	scrappedBody, err := client.FetchEntry(ctx, entries[0].URL)
	if err != nil {
		return nil, fmt.Errorf("fetch DWDS entry: %w", err)
	}

	meaning := scrappedBody.Find(".dwdswb-definition").Eq(0).Text()
	word = scrappedBody.Find(".dwdswb-ft-lemmaansatz").Eq(0).Text()

	definition := &Definition{
		Word:         word,
		Meaning:      meaning,
		PartOfSpeech: entries[0].PartOfSpeech,
	}

	fmt.Println(definition.Meaning, definition.PartOfSpeech, definition.Word)

	return definition, nil
}

func RetrieveDefinition(ctx context.Context, dict Dictionary, word string) (*Definition, error) {
	return dict.Lookup(ctx, word)
}
