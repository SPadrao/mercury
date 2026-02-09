# Mercury - Marketplace Price & Stock Sync

Sistema que simula integração com marketplaces usando API, RabbitMQ e consumer worker. Baseado em experiências práticas com integrações de sistemas, adaptado para fins educacionais e de portfólio.

**Como funciona:** ERP/Sistema envia requisições para atualizar preço/estoque → API valida e enfileira → Consumer processa e (em produção) sincroniza com APIs de marketplaces como Mercado Livre, Shopee, Amazon, OLX, etc.

**Atualmente:** Consumer loga as atualizações. **Próximo passo:** Integrar com APIs reais de marketplaces para sincronização automática.

## 🏗️ Arquitetura

```
ERP/Sistema → API → RabbitMQ → Consumer → Marketplace API
```

- **ERP/Sistema:** Origina as atualizações de preço/estoque
- **API:** Recebe POST com sku/price/stock, valida e publica em fila
- **RabbitMQ:** Desacopla o processamento
- **Consumer:** Consome mensagens de 2 filas (price_updates, stock_updates)
- **Marketplace API:** Sincroniza com Mercado Livre, Shopee, Amazon, OLX, etc.

## 🚀 Setup

### 1. Iniciar todos os serviços com Docker Compose
```bash
docker-compose up -d
```

Aguarde o RabbitMQ ficar healthy (~15s). Verifique:
```bash
docker-compose ps
```

### 2. Testar (Terminal)

**Cenário 1: ERP atualiza preço de produto no Mercado Livre**
```bash
curl -X POST http://localhost:8080/price_update \
  -H "Content-Type: application/json" \
  -d '{"sku":"MLB2024-001","price":89.90}'
```

**Cenário 2: Sistema de estoque sincroniza com Shopee**
```bash
curl -X POST http://localhost:8080/stock_update \
  -H "Content-Type: application/json" \
  -d '{"sku":"SHOPEE-5847","stock":127}'
```

**Cenário 3: Atualização simultânea (preço + estoque)**
```bash
# Preço
curl -X POST http://localhost:8080/price_update \
  -H "Content-Type: application/json" \
  -d '{"sku":"AMAZON-ABC123","price":249.90}'

# Estoque (mesmo SKU)
curl -X POST http://localhost:8080/stock_update \
  -H "Content-Type: application/json" \
  -d '{"sku":"AMAZON-ABC123","stock":50}'
```

Ver logs do consumer:
```bash
docker-compose logs -f consumer
```

Saída esperada:
```
[price_updates] SKU MLB2024-001 price updated -> 89.90
[stock_updates] SKU SHOPEE-5847 stock updated -> 127
[price_updates] SKU AMAZON-ABC123 price updated -> 249.90
[stock_updates] SKU AMAZON-ABC123 stock updated -> 50
```

## 📡 API Endpoints

### POST /price_update
- Body: `{"sku":"PROD001","price":199.90}`
- Validações: sku obrigatório, price > 0
- Status: 200 (sucesso), 400 (JSON inválido), 405 (método errado), 415 (content-type errado), 422 (dados inválidos)

### POST /stock_update
- Body: `{"sku":"PROD001","stock":50}`
- Validações: sku obrigatório, stock >= 0
- Status: Idênticos a price_update

## 📝 Fluxo Completo

1. POST chega na API com sku + price/stock
2. API valida o payload (JSON, tipos, valores)
3. API publica mensagem em `price_updates` ou `stock_updates`
4. Consumer consome da fila
5. Consumer loga: `[fila] SKU ... valor` (simulação)
6. **Em produção:** Fazer requisição para API do marketplace
   - Mercado Livre: `PUT /items/{item_id}`
   - Shopee: `PUT /product/{product_id}`
   - Amazon: `POST /products/pricing`
   - Etc.

## 🔍 Monitorar

**RabbitMQ UI:** http://localhost:15672 (guest/guest)
- Ver filas: `price_updates`, `stock_updates`
- Mensagens enfileiradas
- Consumers conectados

## 🛑 Parar

```bash
# Parar todos os serviços
docker-compose down

# Remover volumes (limpar dados)
docker-compose down -v
```

## 📦 Estrutura

```
mercury/
├── api/               → POST /price_update, /stock_update (validação)
├── consumer/          → Consome 2 filas (price_updates, stock_updates)
├── rabbitmq/          → Config do RabbitMQ
├── docker-compose.yml → Orquestra todos os serviços
└── README.md
```