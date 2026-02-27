package broker

import "sync"

// Message representa a informação que está trafegando no nosso sistema.
type Message struct {
	ID      string
	Payload []byte // Usamos slice de bytes porque é assim que recebemos JSON via HTTP
}

// Topic representa o agrupamento de mensagens.
// É aqui que o "motor" funciona: usamos um canal (channel) para guardar as mensagens.
type Topic struct {
	Name    string
	MsgChan chan Message
}

// Broker é o gerenciador principal.
// Ele armazena um mapa de Tópicos.
type Broker struct {
	topics map[string]*Topic
	mu     sync.RWMutex // O Mutex protege as leituras e escritas concorrentes no mapa 'topics'
}

// NewBroker é o construtor (factory) do nosso Broker.
// Em Go, não temos classes, então usamos funções "New..." para instanciar structs.
func NewBroker() *Broker {
	return &Broker{
		topics: make(map[string]*Topic),
	}
}
