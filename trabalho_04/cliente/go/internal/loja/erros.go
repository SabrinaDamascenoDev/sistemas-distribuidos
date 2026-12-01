package loja

import "fmt"

type ErroAPI struct {
	Status    int
	Codigo    string
	Mensagem  string
	Detalhes  []map[string]any
	RequestID string
	Metodo    string
	Caminho   string
}

func (e *ErroAPI) Error() string {
	return fmt.Sprintf("[HTTP %d %s] %s", e.Status, e.Codigo, e.Mensagem)
}

type ErroConexao struct {
	URL      string
	Mensagem string
	Causa    error
}

func (e *ErroConexao) Error() string {
	return e.Mensagem
}

func (e *ErroConexao) Unwrap() error {
	return e.Causa
}
