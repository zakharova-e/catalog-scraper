package file

import(
	"os"
	"fmt"
	globalModels "github.com/zakharova-e/catalog-scraper/internal/models"
	"github.com/zakharova-e/catalog-scraper/internal/scraper/models"
)

type FileRepository struct{
	outputCh chan models.ItemInfo
	quitCh chan<- struct{}
	file *os.File
}

func NewFileRepository(outputCh chan models.ItemInfo,filename string,quitCh chan<- struct{}) (*FileRepository,error){
	if outputCh == nil{
		return nil, globalModels.ErrEmptyChan
	}
	file,err := os.Create(filename)
	if err!=nil{
		return nil,err
	}
	repo := &FileRepository{
		outputCh: outputCh,
		file: file,
		quitCh: quitCh,
	}
	go repo.PrintToOutput()

	return repo,nil
}

func (repo FileRepository) PrintToOutput() (err error){
	defer func ()  {
		if p:= recover(); p!=nil{
			err = fmt.Errorf("%v", p)
		}
		repo.file.Close()
		close(repo.quitCh)
	}()
	for v := range repo.outputCh{
		repo.file.WriteString(fmt.Sprintf("%s: %.2f %s %s\n",v.DisplayName,v.ListPriceAmount, v.Dimensions, v.ActualWeight))
	}
	return nil
}
