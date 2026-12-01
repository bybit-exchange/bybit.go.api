package models

type OpenApiGetCardLimitReq struct {
	CardId string `json:"cardId"`
}

type CardLimitResponse struct {
	RetCode    int                 `json:"retCode"`
	RetMsg     string              `json:"retMsg"`
	RetExtInfo interface{}         `json:"retExtInfo"`
	Time       int64               `json:"time"`
	Result     *OpenApiCardLimitVO `json:"result"`
}

type OpenApiCardLimitVO struct {
	LimitItems []OpenApiCardLimitItemVO `json:"limitItems"`
}

type OpenApiCardLimitItemVO struct {
	BaseFiat           *string            `json:"baseFiat"`
	ItemType           *CardLimitItemType `json:"itemType"`
	SingleAllowed      *string            `json:"singleAllowed"`
	SingleCustomLimit  *string            `json:"singleCustomLimit"`
	DailyUsed          *string            `json:"dailyUsed"`
	DailyAllowed       *string            `json:"dailyAllowed"`
	DailyCustomLimit   *string            `json:"dailyCustomLimit"`
	MonthlyUsed        *string            `json:"monthlyUsed"`
	MonthlyAllowed     *string            `json:"monthlyAllowed"`
	MonthlyCustomLimit *string            `json:"monthlyCustomLimit"`
	YearlyUsed         *string            `json:"yearlyUsed"`
	YearlyAllowed      *string            `json:"yearlyAllowed"`
	LifeTimeUsed       *string            `json:"lifeTimeUsed"`
	LifeTimeAllowed    *string            `json:"lifeTimeAllowed"`
}

type CardLimitItemType string

type OpenApiListCardReq struct {
	IncludeFinalCards *bool `json:"includeFinalCards"`
}

type CardListResponse struct {
	RetCode    int           `json:"retCode"`
	RetMsg     string        `json:"retMsg"`
	RetExtInfo interface{}   `json:"retExtInfo"`
	Time       int64         `json:"time"`
	Result     *CardListPage `json:"result"`
}

type CardListPage struct {
	PageNo     int             `json:"pageNo"`
	PageSize   int             `json:"pageSize"`
	TotalPage  int             `json:"totalPage"`
	TotalCount int             `json:"totalCount"`
	Data       []OpenApiCardVO `json:"data"`
}

type OpenApiCardVO struct {
	CardId                 *string                `json:"cardId"`
	CardProductCode        *int                   `json:"cardProductCode"`
	ProductId              *int                   `json:"productId"`
	CardHolderName         *string                `json:"cardHolderName"`
	CardType               *CardType              `json:"cardType"`
	MaskedCardNumber       *string                `json:"maskedCardNumber"`
	Pan6                   *string                `json:"pan6"`
	Pan4                   *string                `json:"pan4"`
	CardExpireDate         *string                `json:"cardExpireDate"`
	CardCurrency           *string                `json:"cardCurrency"`
	Status                 *CardStatus            `json:"status"`
	SubStatus              *CardSubStatus         `json:"subStatus"`
	CountryAlpha3          *string                `json:"countryAlpha3"`
	CardActivateTime       *int64                 `json:"cardActivateTime"`
	CreateTime             *int64                 `json:"createTime"`
	AllowOnlineTransaction *bool                  `json:"allowOnlineTransaction"`
	AllowAtmWithdrawal     *bool                  `json:"allowAtmWithdrawal"`
	SupportedCurrencyList  []string               `json:"supportedCurrencyList"`
	ShippingInfo           *OpenApiCardShippingVO `json:"shippingInfo"`
	IsGooglePayAvailable   bool                   `json:"isGooglePayAvailable"`
	IsApplePayAvailable    bool                   `json:"isApplePayAvailable"`
}

type CardType int

type CardStatus int

type CardSubStatus int

type OpenApiCardShippingVO struct {
	DelvProvider         *string `json:"delvProvider"`
	TrackingNo           *string `json:"trackingNo"`
	ShipmentTime         *int64  `json:"shipmentTime"`
	ShippingStatus       *string `json:"shippingStatus"`
	ShippingStatusDetail *string `json:"shippingStatusDetail"`
	TrackingUrl          *string `json:"trackingUrl"`
	AllowToChangeAddress *bool   `json:"allowToChangeAddress"`
	DeliverReminderCode  *string `json:"deliverReminderCode"`
}
