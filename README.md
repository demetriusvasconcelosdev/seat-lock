# Plateia · Reserva de ingressos

Bilheteria de uma sessão de jazz com mapa de lugares, reserva temporária e emissão de bilhete. Projeto de estudo sobre concorrência em uma API Go com MySQL.

## Jornada de compra

Escolha uma das 40 poltronas. Os preços vêm do servidor e usam centavos. A e B custam R$ 120 por pessoa. C, D e E custam R$ 80.

![Mapa de assentos](docs/mapa.png)

A reserva dura 180 segundos. Abra outra aba para acompanhar a indisponibilidade do lugar. A tela consulta o mapa a cada sete segundos. O relógio do servidor determina o vencimento.

![Tempo restante e valor da compra](docs/reserva.png)

Confirme para emitir o ingresso ou libere a poltrona. A compra é simulada, sem integração financeira.

![Bilhete emitido](docs/bilhete.png)

## Consistência

| Operação | Condição e resultado |
| --- | --- |
| `POST /holds` | Uma transação com bloqueio da linha reserva o lugar livre ou vencido. Quem perde a disputa recebe 409. |
| `POST /tickets` | O token identifica a reserva. Se ainda estiver vigente, a compra gera um bilhete. Repetir a operação devolve o mesmo número. |
| `POST /release` | Só aceita reservas sem bilhete. A venda é definitiva para essa sessão. |

O mapa público omite os tokens. O token fica em memória no navegador. Recarregar a página durante a reserva exige aguardar a expiração. Uma reserva vencida retorna 410 enquanto outra pessoa ainda não ocupou o lugar. Depois disso o token antigo retorna 404.

## Limites do domínio

O contexto de parceiros usa [NestJS e Prisma](partners/src/main.ts) para manter o cadastro da sessão no MySQL. A [política de preços](partners/src/domain.ts) valida a tabela da sessão. O serviço de vendas [Go/Gin](tickets/main.go) consulta o parceiro na inicialização para materializar o mapa com os preços daquela sessão. Depois de criado, o mapa conserva os valores da primeira carga.

O agregado [Seat](tickets/domain/seat.go) controla o ciclo da poltrona. A [aplicação](tickets/application/sales.go) recebe portas de persistência, tempo e geração de códigos. O adaptador MySQL executa a mudança em transação com `SELECT ... FOR UPDATE`. O [Kong](kong.yml) recebe as requisições do Next.js em 8080 e as encaminha para a bilheteria em 8081 e o parceiro em 8082. O Compose usa rede do host para o Kong e foi preparado para Linux.

## Executar localmente

Use Go 1.27, Node.js 22, npm, Make e Docker Compose. Rode um projeto por vez, pois as portas do laboratório são compartilhadas. As credenciais do Compose são exclusivas para desenvolvimento local.

1. Execute `docker compose up -d`. Aguarde a inicialização do banco e dos demais contêineres. Acompanhe com `docker compose logs`.
2. Execute `make setup` para instalar dependências e compilar, depois `make test` para os testes de Go e TypeScript.
3. Em terminais separados, na raiz, execute `make service`, `make core` e `make web`, nessa ordem. Aguarde cada serviço iniciar antes do próximo.
4. Abra o [frontend Next.js](http://127.0.0.1:3000), o [Swagger UI](http://127.0.0.1:3000/docs) ou o [contrato OpenAPI](docs/openapi.json). O frontend encaminha `/api` para a porta 8080.
5. Com a pilha ativa e uma base de testes nova, execute `make integration` com Python 3.12. O teste cria registros fictícios. Para parar, interrompa os três processos e execute `docker compose down`.

![Operações disponíveis no Swagger](docs/swagger.png)

Implementação autoral de estudo, restrita a localhost e sem autenticação de usuários. O frontend é uma aplicação React com TypeScript. Os testes de integração usam apenas a biblioteca padrão do Python.
