package strapi

import (
	"fmt"

	"cs-config-parser/internal/config"

	"github.com/go-resty/resty/v2"
	"github.com/sirupsen/logrus"
)

type Client struct {
	config *config.StrapiConfig
	client *resty.Client
	logger *logrus.Logger
}

type ConfigPayload struct {
	Data ConfigData `json:"data"`
}

type ConfigData struct {
	Name         string   `json:"name"`
	Slug         string   `json:"slug"`
	PublishedAt  *string  `json:"publishedAt"` // Указатель, чтобы можно было отправить null
	Settings     Settings `json:"settings"`
	FAQ          []FAQ    `json:"faq"`
	Player       Player   `json:"player"`
	ChildConfigs []int    `json:"childConfigs"`
}

type Settings struct {
	CrossChair         string          `json:"crossChair"`
	GameStartingParams string          `json:"gameStartingParams"`
	MouseSettings      MouseSettings   `json:"mouseSettings"`
	DisplaySettings    DisplaySettings `json:"displaySettings"`
}

type MouseSettings struct {
	DPI                       int     `json:"dpi"`
	MouseFrequency            string  `json:"mouseFrequency"`
	MouseInGameSensitivity    float64 `json:"mouseInGameSensitivity"`
	MouseInZoomSensitivity    float64 `json:"mouseInZoomSensitivity"`
	MouseInWindowsSensitivity string  `json:"mouseInWindowsSensitivity"`
	MouseAcceleration         float64 `json:"mouseAcceleration"`
	MRawinput                 int     `json:"mRawinput"`
}

type DisplaySettings struct {
	Resolution  string `json:"resolution"`
	AspectRatio string `json:"aspectRatio"`
	ScalingMode string `json:"scalingMode"`
	RefreshRate string `json:"refreshRate"`
}

type Player struct {
	Name         string   `json:"name"`
	Country      string   `json:"country"`
	Updated      string   `json:"updated"`
	FaceitRating *int     `json:"faceitRating"`
	FaceitLevel  *int     `json:"faceitLevel"`
	Description  *string  `json:"description"`
	Team         *Team    `json:"team"`
	Links        []string `json:"links"`
}

type Team struct {
	Text string `json:"text"`
}

type FAQ struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ConfigCategory struct {
	ID          int          `json:"id,omitempty"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Configs     []ConfigData `json:"configs,omitempty"`
}

type StrapiResponse struct {
	Data []ConfigCategory `json:"data"`
	Meta struct {
		Pagination struct {
			Page      int `json:"page"`
			PageSize  int `json:"pageSize"`
			PageCount int `json:"pageCount"`
			Total     int `json:"total"`
		} `json:"pagination"`
	} `json:"meta"`
}

type ConfigListResponse struct {
	Data []ConfigData `json:"data"`
}

func New(cfg *config.StrapiConfig, logger *logrus.Logger) *Client {
	client := resty.New()

	baseURL := fmt.Sprintf("http://%s:%d/api", cfg.Host, cfg.Port)
	client.SetBaseURL(baseURL)
	client.SetHeader("Authorization", fmt.Sprintf("Bearer %s", cfg.Token))
	client.SetHeader("Content-Type", "application/json")

	return &Client{
		config: cfg,
		client: client,
		logger: logger,
	}
}

func (c *Client) GetCategories() ([]ConfigCategory, error) {
	c.logger.Debugf("Получение категорий конфигов")

	resp, err := c.client.R().
		SetResult(&StrapiResponse{}).
		Get("/categories")

	if err != nil {
		return nil, fmt.Errorf("ошибка запроса к Strapi: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("неожиданный статус код от Strapi: %d", resp.StatusCode())
	}

	result := resp.Result().(*StrapiResponse)
	c.logger.Debugf("Получено %d категорий конфигов", len(result.Data))

	return result.Data, nil
}

func (c *Client) GetConfig(slug string) (*ConfigData, error) {
	c.logger.Debugf("Получение конфига по slug: %s", slug)

	resp, err := c.client.R().
		SetQueryParams(map[string]string{
			"filters[slug][$eq]":           slug,
			"populate[settings][populate]": "*",
			"populate[player][populate]":   "*",
			"populate[faq]":                "*",
		}).
		SetResult(&ConfigPayload{}).
		Get("/configs")

	if err != nil {
		return nil, fmt.Errorf("ошибка получения конфига в Strapi: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("неожиданный статус код от Strapi при получении конфига: %d", resp.StatusCode())
	}

	result := resp.Result().(*ConfigListResponse)
	if len(result.Data) == 0 {
		return nil, nil
	}

	return &result.Data[0], nil
}

func (c *Client) UpdateConfig(id int, cfg *ConfigPayload) error {
	c.logger.Debugf("Обновление конфига ID %d: %s", id, cfg.Data.Name)

	resp, err := c.client.R().
		SetBody(map[string]interface{}{
			"data": cfg,
		}).
		SetQueryParams(map[string]string{
			"populate[settings][populate]": "*",
			"populate[player][populate]":   "*",
			"populate[faq]":                "*",
		}).
		SetResult(&ConfigPayload{}).
		Put(fmt.Sprintf("/configs/%d", id))

	if err != nil {
		return fmt.Errorf("ошибка обновления конфига в Strapi: %w", err)
	}

	if resp.StatusCode() != 200 {
		return fmt.Errorf("неожиданный статус код от Strapi при обновлении конфига: %d", resp.StatusCode())
	}

	return nil
}
