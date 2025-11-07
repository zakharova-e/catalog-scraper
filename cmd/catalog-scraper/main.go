package main

import (
	"flag"
	"fmt"

	"github.com/zakharova-e/catalog-scraper/internal/models"
	scraperModels "github.com/zakharova-e/catalog-scraper/internal/scraper/models"
	fileRepo "github.com/zakharova-e/catalog-scraper/internal/scraper/repository/file"
	googleRepo "github.com/zakharova-e/catalog-scraper/internal/scraper/repository/google"
	iherbApiRepo "github.com/zakharova-e/catalog-scraper/internal/scraper/repository/iherbApi"
	usecase "github.com/zakharova-e/catalog-scraper/internal/scraper/usecase"
	handler "github.com/zakharova-e/catalog-scraper/internal/scraper/delivery/cmd"
)

var options models.Options


func init(){
	flag.StringVar(&options.Output,"output","output.txt","The name of the file where the result will be printed")
	flag.IntVar(&options.WorkersLimit,"workers",5,"The number of workers which can process concurrently")
	flag.IntVar(&options.RpsLimit,"rps",5,"The number of requests which can be done per second")
}

func main(){
	flag.Parse()
	fmt.Println(options)
	inputCh := make(chan uint,50)
	googleRepo := googleRepo.NewGoogleDocsRepository(inputCh)
	outputCh := make(chan scraperModels.ItemInfo,50)
	quitCh := make(chan struct{})
	fileRepo,err := fileRepo.NewFileRepository(outputCh,"putput.txt",quitCh)
	if err!=nil{
		panic(err)
	}
	infoRepo := iherbApiRepo.NewIherbApiRepository(inputCh,outputCh)
	scraperUsecase := usecase.NewScraperUsecase(googleRepo,infoRepo,fileRepo,quitCh)
	cmdHandler := handler.NewMainHandler(scraperUsecase,options)
	cmdHandler.Process()
}