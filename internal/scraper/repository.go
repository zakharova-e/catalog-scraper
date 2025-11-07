package scraper

import(
	"github.com/zakharova-e/catalog-scraper/internal/scraper/models"
)

type IItemIdsRepository interface{
	LoadItemIds() error
}

type IInfoRepository interface{
	GetItemInfo(id uint) (models.ItemInfo,error)
}

type IOutputRepository interface{
	PrintToOutput() error
}