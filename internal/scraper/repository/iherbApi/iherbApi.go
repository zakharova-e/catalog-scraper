package iherbapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"sync"

	"github.com/zakharova-e/catalog-scraper/internal/scraper/models"
)


const ProductPageUrl = "https://catalog.app.iherb.com/product/"

// default headers values
var (
	HttpDefaultAcceptLanguageHeader = "en-US,en;q=0.8"
	HttpDefaultPlatformHeader       = "Linux"
	HttpDefaultRegionTypeHeader     = "GLOBAL"
	HttpDefaultIhPrefHeader         = "lc=en-US;cc=USD;ctc=AM;wp=kilograms"
	HttpDefaultPrefHeader           = "{\"ctc\":\"AM\",\"crc\":\"USD\",\"crs\":\"2\",\"lac\":\"en-US\",\"storeid\":0,\"som\":\"kilograms\"}"
	HttpDefaultUserAgentHeader      = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/136.0.0.0 Safari/537.36"
	HttpDefaultContentTypeHeader    = "application/json; charset=UTF-8"
)

type IherbApiRepository struct{
	inputChan chan uint
	outputChan chan models.ItemInfo
}

func NewIherbApiRepository(inputChan chan uint,outputChan chan models.ItemInfo) *IherbApiRepository{
	repo := &IherbApiRepository{inputChan: inputChan, outputChan: outputChan}
	repo.startProcessQueueItems()
	return repo
}
func(repo *IherbApiRepository) startProcessQueueItems(){
	go func(){
		wg := &sync.WaitGroup{}
		for id := range repo.inputChan{
			wg.Add(1)
			go func(id uint,wg *sync.WaitGroup){
				fmt.Printf("got id from the queue %d",id)
				info,err := repo.GetItemInfo(id)
				if err == nil{
					fmt.Printf("putting loaded item info into output queue %v",info)
					repo.outputChan <- info
				}
				wg.Done()
			}(id,wg)
		}
		wg.Wait()
		close(repo.outputChan)
	}()
}

func(repo *IherbApiRepository) GetItemInfo(id uint) (models.ItemInfo,error){
	link := ProductPageUrl + strconv.Itoa(int(id))
 	request, err := http.NewRequest("GET", link, nil)
    if err != nil {
        return models.ItemInfo{},err
    }

    request.Header.Set("accept-language", HttpDefaultAcceptLanguageHeader)
	request.Header.Set("platform", HttpDefaultPlatformHeader)
	request.Header.Set("regiontype", HttpDefaultRegionTypeHeader)
	request.Header.Set("ih-pref", HttpDefaultIhPrefHeader)
	request.Header.Set("pref", HttpDefaultPrefHeader)
	request.Header.Set("user-agent", HttpDefaultUserAgentHeader)
	request.Header.Set("content-type", HttpDefaultContentTypeHeader)


    client := &http.Client{}
    resp, err := client.Do(request)
    if err != nil {
        return models.ItemInfo{},err
    }

    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK {
        return models.ItemInfo{},err
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return models.ItemInfo{},err
    }

	var item models.ItemInfo
    err = json.Unmarshal(body, &item)
    if err != nil {
        return models.ItemInfo{},err
    }

    fmt.Printf("Data %v\n",item)

	return item,nil
}

