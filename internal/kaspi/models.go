package kaspi

type OfferRequest struct {
	CityID              string      `json:"cityId"`
	ID                  string      `json:"id"`
	MerchantUID         []string    `json:"merchantUID"`
	Limit               int         `json:"limit"`
	Page                int         `json:"page"`
	Product             Product     `json:"product"`
	SortOption          string      `json:"sortOption"`
	HighRating          interface{} `json:"highRating"`
	SearchText          interface{} `json:"searchText"`
	IsExcellentMerchant bool        `json:"isExcellentMerchant"`
	ZoneID              []string    `json:"zoneId"`
	InstallationID      string      `json:"installationId"`
}

type Product struct {
	Brand            string      `json:"brand"`
	CategoryCodes    []string    `json:"categoryCodes"`
	BaseProductCodes []string    `json:"baseProductCodes"`
	Groups           interface{} `json:"groups"`
}

type OfferResponse struct {
	OffersCount int     `json:"offersCount"`
	Offers      []Offer `json:"offers"`
}

type Offer struct {
	MerchantID         string  `json:"merchantId"`
	MerchantName       string  `json:"merchantName"`
	MerchantRating     float64 `json:"merchantRating"`
	MerchantReviewsQty int     `json:"merchantReviewsQty"`
	Price              float64 `json:"price"`
	CreditMonthlyPrice float64 `json:"creditMonthlyPrice"`
	DeliveryDuration   string  `json:"deliveryDuration"`
	PickupDate         string  `json:"pickupDate"`
}

type ParsedOffer struct {
	MerchantName string  `json:"merchantName"`
	Price        float64 `json:"price"`
}

type ParseResult struct {
	ArticleID   string        `json:"articleId"`
	OffersCount int           `json:"offersCount"`
	Offers      []ParsedOffer `json:"offers"`
}
