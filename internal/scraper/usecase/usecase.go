package usecase

import (
	"github.com/zakharova-e/catalog-scraper/internal/scraper"
)

type ScraperUsecase struct{
	idsRepo scraper.IItemIdsRepository
	infoRepo scraper.IInfoRepository
	outputRepo scraper.IOutputRepository
	quit <-chan struct{}
}

func NewScraperUsecase(idsRepo scraper.IItemIdsRepository,infoRepo scraper.IInfoRepository,outputRepo scraper.IOutputRepository, quit <-chan struct{}) *ScraperUsecase{
	return &ScraperUsecase{
		idsRepo: idsRepo,
		infoRepo: infoRepo,
		outputRepo: outputRepo,
		quit: quit,
	}
}

func (uc *ScraperUsecase) LoadItemsInfo() error{
	err := uc.idsRepo.LoadItemIds()
	if err!= nil{
		return err
	}
	<-uc.quit
	return nil
}