package parser

import (
	"cs-config-parser/internal/config"
	"cs-config-parser/internal/strapi"
	"fmt"
	"strconv"
	"strings"

	"math/big"
	"sync"

	"github.com/gocolly/colly"
	"github.com/sirupsen/logrus"
)

type parser struct {
	config *config.Config
	c      *colly.Collector
	logger *logrus.Logger
	strapi *strapi.Client
}

type Parser interface {
	ParseConigs(categoryName string) error
}

func New(cfg *config.Config, logger *logrus.Logger, strapi *strapi.Client) Parser {
	p := &parser{
		config: cfg,
		c:      colly.NewCollector(),
		logger: logger,
		strapi: strapi,
	}

	p.c.Limit(&colly.LimitRule{
		Parallelism: 32,
		//RandomDelay: 150 * time.Millisecond,
	})

	return p
}

func (p *parser) setupEvents(categoryName string) {
	mu := &sync.Mutex{}
	configPages := make(map[string]struct{}, 0)

	p.c.OnHTML("body", func(h *colly.HTMLElement) {
		slug := strings.Replace(h.Request.URL.String(), p.config.Parser.URL, "", 1)

		if _, ok := configPages[slug]; !ok {
			return
		}

		dpi, err := strconv.Atoi(h.ChildText(".tabs-content.active > div > div:nth-child(1) > span.page-player-val"))
		if err != nil {
			panic(err)
		}
		// faceitElo, err := strconv.Atoi(h.ChildText("#faceit-elo"))
		// if err != nil {
		// 	panic(err)
		// }

		mouseInGameSensitivityBig, _, err := big.ParseFloat(h.ChildText(".tabs-content.active > div > div:nth-child(3) > span.page-player-val"), 10, 256, big.ToNearestEven)
		if err != nil {
			panic(err)
		}
		mouseInGameSensitivity, _ := mouseInGameSensitivityBig.Float64()

		mouseInZoomSensitivityBig, _, err := big.ParseFloat(h.ChildText(".tabs-content.active > div > div:nth-child(4) > span.page-player-val"), 10, 256, big.ToNearestEven)
		if err != nil {
			panic(err)
		}
		mouseInZoomSensitivity, _ := mouseInZoomSensitivityBig.Float64()

		mouseAccelerationBig, _, err := big.ParseFloat(h.ChildText(".tabs-content.active > div > div:nth-child(6) > span.page-player-val"), 10, 256, big.ToNearestEven)
		if err != nil {
			panic(err)
		}
		mouseAcceleration, _ := mouseAccelerationBig.Float64()

		MRawinput, err := strconv.Atoi(h.ChildText(".tabs-content.active > div > div:nth-child(7) > span.page-player-val"))
		if err != nil {
			panic(err)
		}

		cfg := strapi.ConfigData{
			Name: slug,
			Slug: slug,
			Settings: strapi.Settings{
				CrossChair:         "",
				GameStartingParams: "",
				MouseSettings: strapi.MouseSettings{
					DPI:                       dpi,
					MouseFrequency:            h.ChildText(".tabs-content.active > div > div:nth-child(2) > span.page-player-val"),
					MouseInGameSensitivity:    mouseInGameSensitivity,
					MouseInZoomSensitivity:    mouseInZoomSensitivity,
					MouseAcceleration:         mouseAcceleration,
					MouseInWindowsSensitivity: h.ChildText(".tabs-content.active > div > div:nth-child(5) > span.page-player-val"),
					MRawinput:                 MRawinput,
				},
				DisplaySettings: strapi.DisplaySettings{},
			},
			FAQ: []strapi.FAQ{},
			Player: strapi.Player{
				Name: h.ChildText(".page-player-name"),
				//Description:  h.ChildText(".descr-cat-text"),
				//FaceitRating: //faceitElo,
			},
			//ChildConfigs: nil,
		}

		p.logger.Infof("%s, %s, %s", cfg.Slug, cfg.Player.Name, cfg.Settings)
		//p.strapi.UpdateConfig(0, &cfg)
	})

	p.c.OnHTML("a.player", func(h *colly.HTMLElement) {
		hrefToPlayer := h.Attr("href")
		p.logger.Infof("Получили ссылку на игрока %s", hrefToPlayer)
		if hrefToPlayer != "" {
			mu.Lock()
			configPages[hrefToPlayer] = struct{}{}
			mu.Unlock()
			p.c.Visit(fmt.Sprintf("%s%s", p.config.Parser.URL, hrefToPlayer))
		}
		//config, err := p.strapi.GetConfig()
	})

	p.c.OnHTML(".swchItemA > span", func(h *colly.HTMLElement) {
		if !strings.Contains(h.Request.URL.String(), categoryName) {
			return
		}

		p.logger.Infof("Получили текущую страницу пагинации %s", h.Text)
		pageNumber, err := strconv.Atoi(h.Text)
		if err != nil {
			p.logger.Infof("Ошибка парсинга страницы %s", h.Text)
		}
		err = p.c.Visit(fmt.Sprintf("%s/%s?page%d", p.config.Parser.URL, categoryName, pageNumber+1))
		if err != nil {
			p.logger.Infof("Ошибка парсинга страницы %s", pageNumber+1)
		}
	})

	p.c.OnRequest(func(r *colly.Request) {
		p.logger.Infof("Посещаю %s", r.URL)
	})
}

func (p *parser) ParseConigs(categoryName string) error {
	p.setupEvents(categoryName)
	return p.c.Visit(fmt.Sprintf("%s/%s", p.config.Parser.URL, categoryName))
}
