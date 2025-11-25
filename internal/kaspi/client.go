package kaspi

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"time"
)

const (
	baseURL      = "https://kaspi.kz/yml/offer-view/offers/"
	defaultCity  = "710000000"
	maxPages     = 100
	limitPerPage = 5
)

type Client struct {
	httpClient *http.Client
	cityID     string
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		cityID: defaultCity,
	}
}

func NewClientWithCity(cityID string) *Client {
	client := NewClient()
	client.cityID = cityID
	return client
}

func (c *Client) GetCityID() string {
	return c.cityID
}

func ExtractArticleID(input string) (string, error) {
	if matched, _ := regexp.MatchString(`^\d+$`, input); matched {
		return input, nil
	}

	patterns := []string{
		`/p/[^/]+-(\d+)/?`,
		`/p/a-(\d+)/?`,
		`-(\d{6,})/?$`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(input)
		if len(matches) > 1 {
			return matches[1], nil
		}
	}

	return "", fmt.Errorf("could not extract article ID from input: %s", input)
}

func (c *Client) GetOffers(articleID string) (*ParseResult, error) {
	result := &ParseResult{
		ArticleID: articleID,
		Offers:    []ParsedOffer{},
	}

	resp, err := c.fetchPage(articleID, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch first page: %w", err)
	}

	result.OffersCount = resp.OffersCount

	for _, offer := range resp.Offers {
		result.Offers = append(result.Offers, ParsedOffer{
			MerchantName: offer.MerchantName,
			Price:        offer.Price,
		})
	}

	totalPages := (resp.OffersCount + limitPerPage - 1) / limitPerPage
	if totalPages > maxPages {
		totalPages = maxPages
	}

	for page := 1; page < totalPages; page++ {
		pageResp, err := c.fetchPage(articleID, page)
		if err != nil {
			fmt.Printf("Warning: failed to fetch page %d: %v\n", page, err)
			continue
		}

		for _, offer := range pageResp.Offers {
			result.Offers = append(result.Offers, ParsedOffer{
				MerchantName: offer.MerchantName,
				Price:        offer.Price,
			})
		}

		if len(pageResp.Offers) < limitPerPage {
			break
		}
	}

	return result, nil
}

func (c *Client) GetOffersFirstPage(articleID string) (*ParseResult, error) {
	resp, err := c.fetchPage(articleID, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch offers: %w", err)
	}

	result := &ParseResult{
		ArticleID:   articleID,
		OffersCount: resp.OffersCount,
		Offers:      make([]ParsedOffer, 0, len(resp.Offers)),
	}

	for _, offer := range resp.Offers {
		result.Offers = append(result.Offers, ParsedOffer{
			MerchantName: offer.MerchantName,
			Price:        offer.Price,
		})
	}

	return result, nil
}

func (c *Client) fetchPage(articleID string, page int) (*OfferResponse, error) {
	url := baseURL + articleID

	reqBody := OfferRequest{
		CityID:      c.cityID,
		ID:          articleID,
		MerchantUID: []string{},
		Limit:       limitPerPage,
		Page:        page,
		Product: Product{
			Brand:            "",
			CategoryCodes:    []string{},
			BaseProductCodes: []string{},
			Groups:           nil,
		},
		SortOption:          "PRICE",
		HighRating:          nil,
		SearchText:          nil,
		IsExcellentMerchant: false,
		ZoneID:              []string{},
		InstallationID:      "-1",
	}

	jsonBody, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:145.0) Gecko/20100101 Firefox/145.0")
	req.Header.Set("Accept", "application/json, text/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.5")
	req.Header.Set("Accept-Encoding", "gzip, deflate, br")
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	req.Header.Set("X-KS-City", c.cityID)
	req.Header.Set("Origin", "https://kaspi.kz")
	req.Header.Set("DNT", "1")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Referer", fmt.Sprintf("https://kaspi.kz/shop/p/product-%s/", articleID))
	req.Header.Set("Sec-Fetch-Dest", "empty")
	req.Header.Set("Sec-Fetch-Mode", "cors")
	req.Header.Set("Sec-Fetch-Site", "same-origin")

	req.Header.Set("Cookie", fmt.Sprintf("ks.tg=77; kaspi.storefront.cookie.city=%s", c.cityID))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var reader io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "gzip" {
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to create gzip reader: %w", err)
		}
		defer gzReader.Close()
		reader = gzReader
	}

	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var offerResp OfferResponse
	if err := json.Unmarshal(body, &offerResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &offerResp, nil
}
