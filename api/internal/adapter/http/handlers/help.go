package handlers

import (
	_ "embed"
	"net/http"
)

//go:embed helpcontent/RESEND_SETUP.md
var helpContent []byte

// Help godoc
// @Summary  Setup guide (markdown)
// @Tags     help
// @Produce  text/markdown
// @Success  200 {string} string
// @Security Bearer
// @Router   /help [get]
func (h *Handlers) Help(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(helpContent)
}
