package controller

import (
	"encoding/json"
	"net/http"

	"github.com/laysaalves/all-utils/app/service"
)

type MsgController struct{}

type CriarMensagemRequest struct {
	Mensagem string `json:"mensagem"`
}

func (c *MsgController) PostCriarMensagem(w http.ResponseWriter, r *http.Request) {
	var request service.CriarMensagemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Erro ao processar requisição", http.StatusBadRequest)
		return
	}

	response, err := service.CriarMensagem(request)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
