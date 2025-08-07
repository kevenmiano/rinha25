# Envoy gRPC Transcoding

Este diretório contém a configuração do Envoy Proxy para transcodificação gRPC-HTTP.

## Funcionalidades

- **Transcodificação gRPC-Web**: Permite que clientes web façam chamadas gRPC via HTTP
- **Load Balancing**: Distribui requisições entre os 5 nós gRPC usando Round Robin
- **CORS**: Suporte a Cross-Origin Resource Sharing
- **Health Checks**: Monitoramento de saúde dos serviços

## Configuração

### Portas
- **8080**: Porta principal para requisições HTTP/gRPC-Web
- **9901**: Interface administrativa do Envoy

### Endpoints
O Envoy roteia requisições para os seguintes nós:
- `node0:50051`
- `node1:50051`
- `node2:50051`
- `node3:50051`
- `node4:50051`

## Uso

### Acessar a API
```bash
# Via HTTP REST (se configurado com transcodificação)
curl -X POST http://localhost:8080/v1/payments \
  -H "Content-Type: application/json" \
  -d '{"amount": 100.50, "correlation_id": "123"}'

# Via gRPC-Web
curl -X POST http://localhost:8080/grpc \
  -H "Content-Type: application/grpc-web+proto" \
  -H "X-Grpc-Web: 1"
```

### Interface Administrativa
```bash
# Ver estatísticas do Envoy
curl http://localhost:9901/stats

# Ver configuração
curl http://localhost:9901/config_dump
```

## Monitoramento

O Envoy expõe métricas em `/stats` que podem ser coletadas por Prometheus ou outros sistemas de monitoramento.

## Troubleshooting

### Verificar logs
```bash
docker-compose logs envoy
```

### Verificar conectividade
```bash
# Testar conexão com um nó específico
docker-compose exec envoy wget -qO- node0:50051
```
