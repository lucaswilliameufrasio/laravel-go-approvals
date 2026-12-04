# Desenvolvimento local

O Gate usa [Laravel Go v0.1.1](https://pkg.go.dev/go.laravel.com@v0.1.1),
SQLite e Svelte com Inertia. O [`mise.toml`](../mise.toml) fixa Go 1.27.4,
Node.js 26.14.0, Python 3.14.10 e k6 2.4.0. Os workflows usam Ubuntu 26.04.

## Checks

```sh
mise trust
mise install
mise run check
mise run integration
mise run perf -- --profile smoke
```

`check` valida e compila o frontend, verifica formatação e análise estática e
gera o binário de teste. `integration` usa esse binário e os assets com uma
base SQLite descartável. O [benchmark](performance.md) usa um build otimizado
e outra base descartável.

## Demonstração de reinício e retomada

1. Suba HTTP, worker e scheduler conforme o [README](../README.md). O worker
   reconcilia as intenções persistidas a cada 100 ms; o scheduler roda
   `workflow:recover` a cada minuto.
2. Entre como Alice e envie uma versão de teste. Use
   `mise exec -- laravel workflow:list --status=waiting` para conferir a espera
   de `gate.deployment.v1`.
3. Pare o worker com `Ctrl+C`. Em outra sessão, entre como Bruno e aprove.
   A página mostra **Deploy na fila** enquanto o worker está parado.
4. Reinicie o worker no mesmo diretório. O histórico registra um deploy
   simulado para a aprovação. Use `mise exec -- laravel workflow:show <id> --json`
   para consultar as etapas persistidas.

O banco local fica em `database/gate-go.sqlite`. Use esse arquivo ao mover uma
demo Go criada antes da separação. A versão Rust tem seu próprio banco.
Em HTTP local a criptografia do histórico Inertia fica desabilitada.

Para acordar o worker mais cedo, veja a
[configuração opcional de NATS](../README.md#nats-core-opcional).
