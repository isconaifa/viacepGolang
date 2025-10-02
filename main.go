package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type Endereco struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Unidade     string `json:"unidade"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Estado      string `json:"estado"`
	Regiao      string `json:"regiao"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
}

func main() {
	url := "https://viacep.com.br/ws/80530-910/json/"
	resp, err := http.Get(url)
	if err != nil {
		log.Fatalf("erro na requisição: %v", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Fatalf("status não ok: %s, body: %s", resp.Status, string(body))
	}

	var endereco Endereco
	dec := json.NewDecoder(resp.Body)
	if err := dec.Decode(&endereco); err != nil {
		log.Fatalf("erro ao decodificar JSON: %v", err)
	}

	fmt.Printf("CEP: %s\n", endereco.Cep)
	fmt.Printf("Logradouro: %s\n", endereco.Logradouro)
	fmt.Printf("Complemento: %s\n", endereco.Complemento)
	fmt.Printf("Unidade: %s\n", endereco.Unidade)
	fmt.Printf("Bairro: %s\n", endereco.Bairro)
	fmt.Printf("Localidade: %s\n", endereco.Localidade)
	fmt.Printf("UF: %s\n", endereco.Uf)
	fmt.Printf("Estado: %s\n", endereco.Estado)
	fmt.Printf("Região: %s\n", endereco.Regiao)
	fmt.Printf("IBGE: %s\n", endereco.Ibge)
	fmt.Printf("GIA: %s\n", endereco.Gia)
	fmt.Printf("DDD: %s\n", endereco.Ddd)
	fmt.Printf("SIAFI: %s\n", endereco.Siafi)
}
