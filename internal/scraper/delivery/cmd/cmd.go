package cmd

import (
	"github.com/zakharova-e/catalog-scraper/internal/scraper"
	"github.com/zakharova-e/catalog-scraper/internal/models"
)

type MainHandler struct{
	scraperUsecase scraper.IScraperUsecase
	options models.Options
}

func NewMainHandler(scraperUsecase scraper.IScraperUsecase,options models.Options) *MainHandler{
	return &MainHandler{scraperUsecase: scraperUsecase,options: options}
}

func(h *MainHandler) Process() error{
	return h.scraperUsecase.LoadItemsInfo()
}