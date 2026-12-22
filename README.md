# Plateia · Reserva de ingressos

Bilheteria de uma sessão de jazz com mapa de lugares, reserva temporária e emissão de bilhete. Projeto de estudo sobre concorrência em uma API FastAPI com SQLite.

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
| `POST /holds` | Uma atualização condicional reserva o lugar livre ou vencido. Quem perde a disputa recebe 409. |
| `POST /tickets` | O token identifica a reserva. Se ainda estiver vigente, a compra gera um bilhete. Repetir a operação devolve o mesmo número. |
| `POST /release` | Só aceita reservas sem bilhete. A venda é definitiva para essa sessão. |

O mapa público omite os tokens. O token fica em memória no navegador. Recarregar a página durante a reserva exige aguardar a expiração. Uma reserva vencida retorna 410 enquanto outra pessoa ainda não ocupou o lugar. Depois disso o token antigo retorna 404.

### Execução local

Com Python 3.12, na raiz do projeto, execute os comandos abaixo. A interface fica em [localhost:8000](http://localhost:8000).

```sh
python -m venv .venv
. .venv/bin/activate
pip install -r requirements.txt
uvicorn app:app --host 127.0.0.1 --port 8000
```

Use `python -m pytest -q` para executar os testes.

Os testes disputam A1 com oito requisições, repetem a emissão e verificam expiração, liberação e troca de token. O SQLite serializa escritores no mesmo arquivo. Use localmente com dados fictícios.

## Contrato da API

Abra o [Swagger UI](http://localhost:8000/docs) com o serviço em execução ou consulte o [OpenAPI versionado](docs/openapi.json). A rota `GET /health` informa se o processo está ativo.

<details><summary>Visualizar o Swagger local</summary>

![Operações no Swagger UI](docs/swagger.png)

</details>
