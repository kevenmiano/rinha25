# Payment Service com Actor System

Este projeto implementa um serviço de pagamentos usando um sistema de actors para processamento assíncrono.

## Estrutura do Projeto

```
rinha2025/
├── model/
│   └── payment.go           # Modelo de pagamento
├── proto/
│   ├── payment.proto        # Contrato proto3
│   └── README.md           # Documentação do proto
├── examples/
│   └── payment_example.go   # Exemplo de uso
├── main.go                  # Servidor principal
├── Makefile                 # Comandos de build
└── README.md               # Esta documentação
```

## Contrato Proto3

O projeto inclui um contrato proto3 para definir a interface do serviço de pagamentos:

### Mensagens Principais:
- **Payment**: Representa uma transação de pagamento
- **CreatePaymentRequest/Response**: Para criar pagamentos
- **GetPaymentRequest/Response**: Para buscar pagamentos
- **ListPaymentsRequest/Response**: Para listar pagamentos

### Serviço:
```protobuf
service PaymentService {
  rpc CreatePayment(CreatePaymentRequest) returns (CreatePaymentResponse);
  rpc GetPayment(GetPaymentRequest) returns (GetPaymentResponse);
  rpc ListPayments(ListPaymentsRequest) returns (ListPaymentsResponse);
}
```

## Como Usar

### 1. Executar o exemplo:
```bash
go run examples/payment_example.go
```

### 2. Executar o servidor principal:
```bash
go run main.go
```

### 3. Gerar código do proto (opcional):
```bash
make install-proto
make proto
```

## Modelo Payment

O modelo `Payment` inclui:

### Campos:
- `correlationID`: ID único da transação
- `amount`: Valor do pagamento
- `requestedAt`: Data/hora da requisição

### Métodos:
- `NewPayment()`: Construtor
- `ToMap()`: Converte para mapa
- `FromMap()`: Cria a partir de mapa
- Getters e setters para todos os campos

## Exemplo de Uso

```go
// Criar pagamento
payment := model.NewPayment("123", 100.50, time.Now())

// Converter para mapa
paymentMap := payment.ToMap()

// Converter para JSON
paymentJSON, _ := json.Marshal(paymentMap)

// Atualizar valores
payment.SetAmount(150.75)
payment.SetRequestedAt(time.Now().Add(time.Hour))
```

## Comandos Disponíveis

```bash
# Instalar dependências
make deps

# Executar exemplo
go run examples/payment_example.go

# Executar servidor
go run main.go

# Gerar código proto
make proto

# Limpar arquivos gerados
make clean

# Build da aplicação
make build
```

## Tecnologias Utilizadas

- **Go**: Linguagem principal
- **Proto3**: Contrato de interface
- **Actor System**: Processamento assíncrono
- **gRPC**: Comunicação entre serviços (opcional)
# rinha25
