package paperless

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"andreas-marschke.name/paperless/paperless-paperboy/config"
)

type PaperlessClient struct {
	Config config.PaperlessConfig
	C http.Client
}

type PaperlessDocument struct {
	Id string
	Title string
	Tags []int
	File []byte
	FileName string
	FileExtension string
}

type PaperlessList struct {
	Documents []PaperlessDocument
}


func NewClient(conf config.PaperlessConfig) (client PaperlessClient) {
	return PaperlessClient{Config: conf, C: http.Client{}}
}

func (p *PaperlessClient) GetMetaData(id string) map[string]any {
	return p.MakeJSONRequest(fmt.Sprintf("/api/documents/%v/", id))
}

func (p *PaperlessClient) ListByTag(tag string) PaperlessList {
	data := p.MakeJSONRequest(fmt.Sprintf("/api/documents/?query=tag:%v", tag))
	collection := PaperlessList{ Documents: make([]PaperlessDocument, 0)}

	if len(data) > 0 && len(data["results"].([]any)) > 0 {

		for _, record := range data["results"].([]any) {
			d := record.(map[string]any)["id"].(float64)
			title := record.(map[string]any)["title"].(string)

			item := PaperlessDocument{Id: fmt.Sprintf("%v", int(d)), Title: title}
			collection.Documents = append(collection.Documents, item)
		}
	}

	return collection
}

func (p *PaperlessClient) SearchByText(query string) PaperlessList {
	data := p.MakeJSONRequest(fmt.Sprintf("/api/documents/?query=%v", url.QueryEscape(query)))
	collection := PaperlessList{Documents: make([]PaperlessDocument, 0)}

	if len(data) > 0 && len(data["results"].([]any)) > 0 {

		for _, record := range data["results"].([]any) {
			d := record.(map[string]any)["id"].(float64)
			title := record.(map[string]any)["title"].(string)

			item := PaperlessDocument{Id: fmt.Sprintf("%v", int(d)), Title: title}
			collection.Documents = append(collection.Documents, item)
		}
	}
	return collection
}

func (p *PaperlessClient) DownloadDocument(id string) PaperlessDocument {
	metadata := p.GetMetaData(id)
	data := p.DownloadFile(id)
	fileExtensions, _  := mime.ExtensionsByType(metadata["mime_type"].(string))
	return PaperlessDocument{
		Id: id,
		Title: metadata["title"].(string),
		File: data,
		FileName: fmt.Sprintf("%v.%v", metadata["title"].(string), fileExtensions[0]),
		FileExtension: fileExtensions[0],
	}
}

func (p *PaperlessClient) DownloadFile(id string) []byte {
	return p.MakeRequest(fmt.Sprintf("/api/documents/%v/download/?original=true", id))
}

func (p *PaperlessClient) MakeJSONRequest(path string) map[string]any {

	url := p.Config.ServerURL
	req, _ := http.NewRequest("GET", fmt.Sprintf("%v%v", url, path), nil)
	log.Printf("API: %v", fmt.Sprintf("%v%v", url, path))
	req.Header.Add("Authorization", fmt.Sprintf("Token %v", p.Config.Token))

	resp, err := p.C.Do(req)
	if err != nil {
		log.Printf("Failed to make request: %v", err.Error())
	}

	defer resp.Body.Close()

	if resp.StatusCode > 201 {
		log.Fatalf("Response was: %i", resp.StatusCode)
		return nil
	}

	var generic map[string]any

	json.NewDecoder(resp.Body).Decode(&generic)

	return generic
}

func (p *PaperlessClient) MakeRequest(path string) []byte {
	url := p.Config.ServerURL
	req, _ := http.NewRequest("GET", fmt.Sprintf("%v%v", url, path), nil)

	req.Header.Add("Authorization", fmt.Sprintf("Token %v",p.Config.Token))

	resp, err := p.C.Do(req)
	if err != nil {
		log.Printf("Failed to make Request: %v", err.Error())
	}

	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	return data
}
