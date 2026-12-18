# Instruções para agentes

## Fluxo: local, depois `dev`, depois `main`

- Teste primeiro na própria máquina: rode as verificações abaixo, suba o servidor com `go run .` e confira a tela em http://localhost:8080 (o navegador permite captura de tela em `localhost` sem HTTPS). Só faça push depois disso.
- A `dev` (homologação, https://hmlcast.rbcj.com.br) é para testes que precisam vir de fora da máquina (outra rede, celular, vários espectadores) ou para o dono e os amigos testarem. Não use a hml para validar o que dá para ver local.
- Todo commit vai primeiro para a branch `dev`. Nunca faça commit nem push direto na `main`.
- A `main` só recebe código depois que, na `dev`:
  1. os workflows **CI**, **Docker** e, se `agent/**` mudou, **Agent (Windows)** terminaram com sucesso;
  2. o deploy de homologação (job `deploy` do workflow Docker) subiu e https://hmlcast.rbcj.com.br responde.
- Com tudo verde, promova sem criar commit novo:

  ```sh
  git checkout main
  git merge --ff-only dev
  git push origin main
  ```

- Push na `main` faz deploy automático em produção (https://cast.rbcj.com.br). Se algum teste falhar na `dev`, corrija na `dev` e repita; não leve para a `main`.
- Release (tag `v*`) só a partir de um commit que já está na `main`.

## Verificações locais antes do push

```sh
gofmt -l .
go vet ./...
go test -race -count=1 ./...
node --test web/test/*.test.js
(cd agent && gofmt -l . && go test -count=1 ./...)
```

O CI recusa código fora do `gofmt`.
