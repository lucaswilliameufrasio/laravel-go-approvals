# Gate — Laravel Go

Demonstração de aprovação de deploy com Laravel Go, Inertia, Svelte e SQLite.
Projeto gerado com a CLI oficial v0.4.2: `laravel new --go laravel-go-approvals`.
A [edição Rust](https://github.com/lucaswilliameufrasio/laravel-rust-approvals) tem seu próprio repositório.

## Rodar

Com a [CLI oficial](https://laravel.com/go/docs/installation) no `PATH` e o mise 2026.12.1 ou posterior:

```sh
mise trust
mise install
mise run check
mkdir -p database
test -f .env || cp .env.example .env
mise exec -- laravel key:generate  # só na primeira vez
mise exec -- laravel migrate
mise exec -- laravel db:seed demo
mise exec -- laravel serve --host 127.0.0.1 --port 8001
```

Em outros dois terminais, rode:

```sh
mise exec -- laravel queue:work database --sleep=1
mise exec -- laravel schedule:work --quiet
```

Abra [Entrar](http://127.0.0.1:8001/login). Use Alice para criar o pedido e
Bruno, em outra sessão, para aprovar. O resultado aparece no histórico.
Pare o worker após a suspensão e antes da decisão para demonstrar a retomada
durável quando ele voltar.

### NATS Core opcional

Para testar com um broker local iniciado por `nats-server -a 127.0.0.1 -p 4222`,
configure `GATE_NATS_URL=nats://127.0.0.1:4222` no servidor, scheduler e worker.
Use o mesmo `GATE_NATS_SUBJECT` nos três processos (`gate.queue.wake` por padrão,
ou um subject próprio por instância em um broker compartilhado).

```sh
GATE_NATS_URL=nats://127.0.0.1:4222 mise exec -- laravel queue:work database --sleep=0
```

O NATS só acorda o worker. O SQLite preserva a fila e permite continuar
processando jobs quando o broker estiver desligado.

## Verificar

```sh
mise run check
mise run integration
mise run perf -- --profile smoke
```

[Contrato de aprovação](docs/contrato-de-aprovacao.md) · [Desenvolvimento local](docs/desenvolvimento-local.md) · [Performance](docs/performance.md) · [Licença MIT](LICENSE)
