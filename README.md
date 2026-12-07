# Gate — aprovação de deploy com Laravel Go

**Gate** é o portão entre uma mudança pronta e o deploy: nada passa sem uma decisão humana registrada. Esta é a edição em **Laravel Go**; a [edição Rust](https://github.com/lucaswilliameufrasio/laravel-rust-approvals) implementa o mesmo produto e o mesmo [contrato de aprovação](docs/contrato-de-aprovacao.md).

![Fila de solicitações do Gate](docs/screenshots/02-solicitacoes.png)

## O nome

Um *gate* é o portão que separa o que está pronto do que pode entrar em produção. A demo mostra exatamente essa passagem: o solicitante descreve a mudança, um segundo aprovador decide e só a aprovação registrada libera o efeito — aqui, um deploy simulado.

O nome também lembra o que o projeto **não** é: não é uma esteira de deploy nem um painel de infraestrutura. É a barreira auditável de aprovação entre os dois.

## O que resolve

- **Separação de funções**: quem pede não pode aprovar a própria solicitação; o aprovador precisa ser outro usuário elegível.
- **Prazo explícito**: a solicitação nasce com 24 horas para decidir; depois disso ela expira e não aceita mais decisão.
- **Decisão durável e auditável**: estado e evento final são gravados na mesma transação, com ator, horário e motivo.
- **Retomada após queda**: o workflow espera a decisão; o worker pode reiniciar, e `gate:reconcile` recupera intenções de início/sinal persistidas.
- **Idempotência**: uma chave de envio evita duplicar a solicitação; uma chave de decisão evita duplicar a decisão.
- **Deploy simulado**: a aprovação não chama infraestrutura real; grava um efeito local único (`simulated_deploys`) para provar o fluxo.
- **Falha do efeito não apaga a decisão**: a decisão continua válida e a interface mostra o resultado do deploy separadamente.
- **Wakeup opcional com NATS**: o broker só acorda o worker; a fila e os leases continuam no SQLite.

## Jornada

```mermaid
flowchart LR
  A[Solicitante] -->|nova solicitação| B[Pendente]
  B -->|aprovar| C[Aprovada]
  B -->|rejeitar com motivo| D[Rejeitada]
  B -->|24h sem decisão| E[Expirada]
  C --> F[Deploy simulado registrado]
  D --> G[Sem deploy]
  E --> G
```

## Por dentro

<p align="center">
  <img src="docs/screenshots/01-login.png" alt="Login com contas de demonstração" width="49%">
  <img src="docs/screenshots/03-nova-solicitacao.png" alt="Formulário de nova solicitação" width="49%">
</p>
<p align="center">
  <img src="docs/screenshots/04-solicitacao-pendente.png" alt="Detalhe de uma solicitação pendente" width="49%">
  <img src="docs/screenshots/05-decisao.png" alt="Aprovador registrando a decisão" width="49%">
</p>
<p align="center">
  <img src="docs/screenshots/06-deploy-aprovado.png" alt="Solicitação aprovada com deploy simulado registrado" width="82%">
</p>

## Rodar

Requisitos: a [CLI oficial](https://laravel.com/go/docs/installation) no `PATH`, mise 2026.12.1 ou posterior, Go 1.27 e Node.js 26.

```sh
mise trust
mise install
mise run check

mkdir -p database
test -f .env || cp .env.example .env
mise exec -- laravel key:generate   # só na primeira vez
mise exec -- laravel migrate
mise exec -- laravel db:seed demo
mise exec -- laravel serve --host 127.0.0.1 --port 8001
```

Em outros dois terminais, suba o worker e o scheduler:

```sh
mise exec -- laravel queue:work database --sleep=1
mise exec -- laravel schedule:work --quiet
```

Abra [http://127.0.0.1:8001/login](http://127.0.0.1:8001/login).

| Conta | Papel | Uso |
| --- | --- | --- |
| `alice@gate.test` | solicitante | cria e acompanha solicitações |
| `bruno@gate.test` | aprovador | aprova ou rejeita solicitações de outra pessoa |

Senha das duas contas: `gate-demo-2026`.

Pare o worker depois que a solicitação estiver em espera e antes da decisão; ao reiniciá-lo, o histórico mostra a retomada e o deploy simulado.

### NATS Core opcional

<details>
<summary>Como configurar o broker</summary>

Com um broker local (`nats-server -a 127.0.0.1 -p 4222`), configure `GATE_NATS_URL` no servidor, scheduler e worker. O subject padrão é `gate.queue.wake`.

```sh
GATE_NATS_URL=nats://127.0.0.1:4222 mise exec -- laravel queue:work database --sleep=0
```

O NATS só acorda o worker ocioso. Se o broker cair, o SQLite continua processando a fila por polling.

</details>

## Verificar

```sh
mise run check
mise run integration
mise run perf -- --profile smoke
```

- `check`: svelte-check, build do Vite, `gofmt`, `go vet`, `go test` e `go build`.
- `integration`: sobe HTTP, worker e scheduler reais, usa SQLite em disco e cobre login/CSRF, replay de criação, filtros, 403/404, autoaprovação, decisão concorrente, retomada após queda, timeout, rejeição e lote.
- `perf`: build release, jornada com k6 e relatório de CPU/RSS/fila.

O Python e o k6 em `scripts/` não são dependência do app. São a esteira **preta no branco**: `verify-approvals.py` dirige os processos reais e o SQLite, e `benchmark-gate.py` mede o comportamento com carga. Testes in-process não provariam queda de worker, retomada nem recuperação de lote.

## Estrutura

Package by feature em `internal/`, com `bootstrap/app.go` como composição:

```text
main.go
bootstrap/app.go
database/migrations/        # migrations.All agregando as features
internal/
  identity/                 # User, login/logout, seed, migration
  approvals/                # modelo, inputs, decisão durável, HTTP, migration
  deployments/              # workflow, relay/reconciliação, comando, migration
  proof/                    # job de controle, comando, migration
  platform/queue/           # driver NATS opcional
resources/js/pages/         # páginas Svelte
```

## Limites da demo

- O deploy é **simulado** (`simulated_deploys`); nada é enviado para produção.
- O cenário suportado é uma instância, um worker e SQLite local.
- A decisão e o efeito são duráveis no banco; efeitos externos reais exigiriam idempotência no destino ou reconciliação explícita.

## Documentação

[Contrato de aprovação](docs/contrato-de-aprovacao.md) · [Desenvolvimento local](docs/desenvolvimento-local.md) · [Performance](docs/performance.md) · [Edição Rust](https://github.com/lucaswilliameufrasio/laravel-rust-approvals) · [Licença MIT](LICENSE)
