package service

import (
	"github.com/laysaalves/all-utils/app/dto"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"github.com/joho/godotenv"
)

type CriarMensagemRequest struct {
	Mensagem string `json:"mensagem"`
}

func init() {
    if err := godotenv.Load(); err != nil {
        fmt.Println("Arquivo .env não encontrado")
    }
}

func CriarMensagem(request CriarMensagemRequest) (*dto.ResponseDTO, error) {
	webhookURL := os.Getenv("DISCORD_WEBHOOK")
	if webhookURL == "" {
		return nil, errors.New("Webhook URL não configurada no arquivo .env")
	}

	payload, err := json.Marshal(map[string]string{
		"content": request.Mensagem,
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao serializar payload: %w", err)
	}

	httpResponse, err := http.Post(webhookURL, "application/json", bytes.NewBuffer(payload))
	if err != nil {
		fmt.Println("Falha ao enviar mensagem para o Discord:", err)
		return nil, fmt.Errorf("erro ao enviar requisição: %w", err)
	}
	defer httpResponse.Body.Close()

	if httpResponse.StatusCode != http.StatusOK && httpResponse.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(httpResponse.Body)
		fmt.Println("Falha ao enviar mensagem para o Discord. Status:", httpResponse.Status, "Resposta:", string(body))
		return nil, fmt.Errorf("falha ao enviar mensagem, status: %s", httpResponse.Status)
	}

	fmt.Println("Mensagem enviada com sucesso para o Discord.")
	return &dto.ResponseDTO{Text: "Mensagem enviada com sucesso."}, nil
}
