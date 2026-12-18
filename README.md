# QuickCast

Compartilhamento de tela ponto a ponto via **WebRTC** direto no navegador, escrito em **Go**, com geração de **link único encurtado de 9 dígitos** e interface limpa inspirada no **Microsoft Fluent Design**.

## Recursos

- **Transmissão via navegador (`getDisplayMedia`)**: compartilhe tela inteira, janela ou aba, com opção de áudio do sistema/aba e controle de qualidade (1080p 30/60fps ou 720p).
- **Código único de 9 dígitos + link curto**: cada transmissão gera um código criptograficamente aleatório (ex.: `482 910 374`) acessível diretamente em `https://seu-dns.com/482910374`.
- **Múltiplos espectadores simultâneos**: conexão P2P WebRTC criptografada (DTLS-SRTP) para cada espectador, troca de tela sem derrubar o link e pausa rápida de vídeo.
- **Interface Microsoft Fluent Design 2**: tema claro (Mica) e escuro automático/alternável, suporte a **PT-BR** e **EN**, modo tela cheia, Picture-in-Picture e métricas em tempo real (resolução, FPS e latência).
- **Áudio sem Discord**: com o **QuickCast Audio** (programa opcional para Windows 11), transmita a tela inteira com todos os sons do PC, menos a call.
- **Upload sob controle**: o limite de upload é dividido entre os espectadores e recua sozinho quando a conexão satura. Usa o codec mais eficiente que o PC codifica em hardware (AV1, H.265, VP9 ou H.264). A mídia continua 100% ponto a ponto.
- **Pronto para produção em Docker**: imagem distroless multi-arquitetura (`linux/amd64` e `linux/arm64`) construída e assinada (Sigstore / SLSA) no GitHub Actions.

---

## Subindo no seu servidor com Docker Compose

```sh
git clone https://github.com/robertocjunior/quickcast.git
cd quickcast
cp .env.example .env
```

Edite o `.env` informando o seu DNS (e a porta se quiser mudar da `8080`):

```env
DOMAIN=cast.seudominio.com
APP_PORT=8080
```

Suba o container:

```sh
docker compose up -d
```

### Configuração no Nginx Proxy Manager (NPM)

Crie um **Proxy Host** apontando para `<ip-do-server>:8080` com:

1. **Domain Names**: o mesmo domínio configurado em `DOMAIN` (ex.: `cast.seudominio.com`)
2. **Websockets Support**: **Ativado** (obrigatório para a sinalização WebRTC em `/ws`)
3. **SSL**: certificado Let's Encrypt com **Force SSL** ativado (os navegadores exigem HTTPS para captura de tela via `getDisplayMedia`)

---

## QuickCast Audio (Windows 11)

Só quem transmite precisa dele. O navegador não consegue excluir um aplicativo da captura; este programa faz isso pela API de *process loopback* do Windows e entrega o áudio à página por `ws://127.0.0.1:47810`, acessível apenas no próprio PC.

1. Baixe `quickcast-audio.exe` na [última release](https://github.com/robertocjunior/quickcast/releases/latest) e abra. Deixe a janela aberta.
2. No site, escolha **Todo o PC, menos o Discord** em "Áudio da transmissão" e inicie.
3. Na primeira vez, confirme o site na janela do QuickCast Audio. Se o navegador pedir acesso à rede local, permita também.

| Opção | Descrição |
| --- | --- |
| `-exclude` | Executáveis fora da captura, separados por vírgula (padrão: Discord, PTB, Canary, Development e Vesktop). O Windows exclui um aplicativo por vez |
| `-origin` | Sites liberados sem perguntar, ex.: `https://cast.seudominio.com` |

Os sites permitidos ficam em `%AppData%\QuickCast\origins.json`. O Discord aberto **no navegador** não é excluído; use o aplicativo.

```sh
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o dist/quickcast-audio.exe ./cmd/quickcast-audio
```

Teste da captura real, no Windows (PowerShell): `$env:QUICKCAST_LIVE=1; go test -v -run TestLiveCapture ./cmd/quickcast-audio`

---

## Variáveis de ambiente

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `DOMAIN` | *(vazio)* | Domínio DNS público (ex.: `cast.seudominio.com`) usado no link encurtado |
| `APP_PORT` | `8080` | Porta exposta no host pelo `docker-compose.yml` |
| `PUBLIC_URL` | `https://${DOMAIN}` | URL base completa para links encurtados (opcional quando `DOMAIN` está definido) |
| `PORT` | `8080` | Porta HTTP interna da aplicação |
| `MAX_ROOMS` | `100` | Limite máximo de transmissões simultâneas |
| `MAX_VIEWERS` | `16` | Limite máximo de espectadores por transmissão |
| `CREATE_RATE_PER_MIN` | `30` | Limite de criação de salas por IP por minuto |
| `STUN_URLS` | Google STUN | Lista separada por vírgula de servidores STUN |
| `TURN_URL` | *(vazio)* | Servidor(es) TURN opcional para redes corporativas atrás de NAT simétrico |
| `TURN_USERNAME` | *(vazio)* | Usuário do servidor TURN |
| `TURN_CREDENTIAL` | *(vazio)* | Senha/credencial do servidor TURN |
| `ICE_SERVERS` | *(vazio)* | JSON completo de `RTCIceServer[]` (sobrescreve `STUN_URLS`/`TURN_*`) |

---

## Agente Windows (bandeja do sistema · Tela Inteira sem áudio do Discord)

Para transmitir a **Tela Inteira com o áudio do PC ignorando automaticamente o aplicativo Discord Desktop instalado**, baixe o instalador `QuickCast-Setup-*.exe` na aba **[Releases](https://github.com/robertocjunior/quickcast/releases)**:

- **Instalável sem permissão de administrador** (`%LocalAppData%\QuickCast`).
- **Roda silenciosamente em segundo plano na bandeja do sistema** e inicializa junto com o Windows (`HKCU\...\Run`).
- **Zero avisos ou popups de atualização** — nunca interrompe nem fica pedindo update.
- **Exclusão nativa do Discord (Windows 10/11 WASAPI Process Loopback)**: exclui toda a árvore de processos de `Discord.exe` (`DiscordPTB.exe`, `DiscordCanary.exe`) automaticamente, mesmo se você abrir ou reiniciar o Discord no meio da transmissão.
- **1 clique para transmitir**: clique duplo no ícone da bandeja (ou botão direito → *Iniciar transmissão*) já gera o código de 9 dígitos e copia o link curto (`https://seu-dns.com/123456789`) para a área de transferência. Quem assiste continua abrindo normalmente no navegador, sem instalar nada.
- **Servidor padrão `https://cast.rbcj.com.br`**: o instalador já vem com esse endereço preenchido. Quem tem a própria instalação troca pelo seu domínio na tela *Servidor QuickCast* do instalador, ou depois em *Configurações* (botão direito no ícone da bandeja). Instalação silenciosa com outro servidor: rode `quickcast-agent.exe --configure-server https://cast.seudominio.com` após instalar.
- **Build com outro servidor padrão**: `go build -ldflags "-X github.com/robertocjunior/quickcast/agent/internal/config.DefaultServerURL=https://cast.seudominio.com"` e `ISCC.exe /DDefaultServer=https://cast.seudominio.com agent\installer\quickcast.iss`.

---

## Branches e ambientes

| Branch | Imagem Docker | Ambiente | Endereço |
| --- | --- | --- | --- |
| `main` | `ghcr.io/robertocjunior/quickcast:latest` | Produção | https://cast.rbcj.com.br |
| `dev` | `ghcr.io/robertocjunior/quickcast:dev` | Homologação | https://hmlcast.rbcj.com.br |

Fluxo de trabalho:

1. Desenvolva e faça push na `dev`. A homologação é atualizada sozinha em `hmlcast.rbcj.com.br`.
2. Validou? Leve para a `main` (`git checkout main && git merge --ff-only dev && git push`). A produção é atualizada sozinha em `cast.rbcj.com.br`.
3. Release com binários e instalador continua saindo só com tag `v*` (ver abaixo).

O instalador Windows gerado pelo workflow *Agent* a partir da `dev` já vem apontado para `https://hmlcast.rbcj.com.br`; o da `main` e o das releases, para `https://cast.rbcj.com.br`.

## Deploy automático (GitHub Actions)

Todo push na `main` ou na `dev` que mexe no servidor (`**.go`, `web/**`, `Dockerfile`, `deploy/**`) roda o workflow **Docker**: testa, publica a imagem e, no job `deploy`, entra por SSH no servidor e sobe a versão recém-publicada (tag exata `sha-<commit>`).

No servidor cada ambiente fica em uma pasta própria, criada pelo próprio deploy (`deploy/deploy.sh`):

| Ambiente | Pasta | Container | Porta (só `127.0.0.1`) |
| --- | --- | --- | --- |
| Produção | `/opt/docker/quickcast/prod` | `quickcast-prod` | `8080` |
| Homologação | `/opt/docker/quickcast/hml` | `quickcast-hml` | `8081` |

O deploy espera o *healthcheck* do container ficar `healthy` e depois confere se o endereço público responde. Se falhar, o job mostra os últimos logs do container.

Ajustes que o deploy não controla (TURN, `MAX_ROOMS`, `MAX_VIEWERS`, `MEM_LIMIT`) ficam em `/opt/docker/quickcast/<prod|hml>/override.env` no servidor e são mantidos a cada deploy.

### Secrets do repositório

| Secret | Conteúdo |
| --- | --- |
| `DEPLOY_HOST` | IP ou DNS do servidor |
| `DEPLOY_USER` | Usuário SSH (precisa rodar `docker`) |
| `DEPLOY_SSH_KEY` | Chave privada SSH exclusiva do deploy (a pública vai no `~/.ssh/authorized_keys` do servidor) |
| `DEPLOY_KNOWN_HOSTS` | Saída de `ssh-keyscan <servidor>` (o deploy recusa host desconhecido) |

### Proxy hosts no Nginx Proxy Manager

O NPM roda em `network_mode: host`, então aponta direto para `127.0.0.1`:

| Domain Names | Scheme | Forward Hostname/IP | Forward Port | Websockets Support | SSL |
| --- | --- | --- | --- | --- | --- |
| `cast.rbcj.com.br` | `http` | `127.0.0.1` | `8080` | Ativado | Let's Encrypt + Force SSL + HTTP/2 |
| `hmlcast.rbcj.com.br` | `http` | `127.0.0.1` | `8081` | Ativado | Let's Encrypt + Force SSL + HTTP/2 |

### Rodar o deploy manualmente

Em **Actions → Docker → Run workflow**, escolha a branch (`main` ou `dev`).

## CI/CD e Segurança

Seguindo os padrões de CI/CD de [`navi`](https://github.com/robertocjunior/navi):

- **CI (`.github/workflows/ci.yml`)**: verifica `gofmt`, `go vet`, `go test -race`, `govulncheck` e build da imagem Docker em todo push na `main`/`dev` e em PRs.
- **Docker (`.github/workflows/docker.yml`)**: a cada push na `main` ou na `dev`, executa testes + `govulncheck`, publica a imagem multi-arch (`linux/amd64`, `linux/arm64`) em `ghcr.io/robertocjunior/quickcast` (`:latest` na `main`, `:dev` na `dev`, mais `:sha-<commit>`), anexa atestado de proveniência **Sigstore / SLSA** e faz o deploy automático (ver [Deploy automático](#deploy-automático-github-actions)).
- **Release (`.github/workflows/release.yml`)**: ao criar uma tag semver (`git tag v0.1.0 && git push origin v0.1.0`), publica os binários estáticos, a imagem Docker versionada e os atestados SLSA na GitHub Release.
- Todas as GitHub Actions são fixadas por SHA de commit com permissões mínimas por job.

### Verificação da imagem

```sh
docker pull ghcr.io/robertocjunior/quickcast:latest
gh attestation verify oci://ghcr.io/robertocjunior/quickcast:latest -R robertocjunior/quickcast
```

## Desenvolvimento local

```sh
go test -race ./...
node --test web/test/*.test.js
go run .
# Acesse http://localhost:8080
```

## Licença

[GNU Affero General Public License v3.0](LICENSE)
