# QuickCast

Compartilhamento de tela ponto a ponto via **WebRTC** direto no navegador, escrito em **Go**, com geração de **link único encurtado de 9 dígitos** e interface limpa inspirada no **Microsoft Fluent Design**.

## Recursos

- **Transmissão via navegador (`getDisplayMedia`)**: compartilhe tela inteira, janela ou aba, com opção de áudio do sistema/aba e controle de qualidade (1080p 30/60fps ou 720p).
- **Código único de 9 dígitos + link curto**: cada transmissão gera um código criptograficamente aleatório (ex.: `482 910 374`) acessível diretamente em `https://seu-dns.com/482910374`.
- **Múltiplos espectadores simultâneos**: conexão P2P WebRTC criptografada (DTLS-SRTP) para cada espectador, troca de tela sem derrubar o link e pausa rápida de vídeo.
- **Interface Microsoft Fluent Design 2**: tema claro (Mica) e escuro automático/alternável, suporte a **PT-BR** e **EN**, modo tela cheia, Picture-in-Picture e métricas em tempo real (resolução, FPS e latência).
- **Pronto para produção em Docker**: imagem distroless multi-arquitetura (`linux/amd64` e `linux/arm64`) construída e assinada (Sigstore / SLSA) no GitHub Actions.

---

## Subindo no seu servidor com Docker Compose

> **Importante:** os navegadores exigem **HTTPS** (contexto seguro) para permitir captura de tela (`getDisplayMedia`). Por isso o `docker-compose.yml` padrão inclui o **Caddy**, que gera e renova automaticamente o certificado Let's Encrypt para o seu DNS.

### Opção 1 — HTTPS automático com Caddy (recomendado)

Aponte o registro **DNS A/AAAA** do seu domínio (ex.: `cast.seudominio.com`) para o IP do servidor com as portas `80` e `443` liberadas:

```sh
git clone https://github.com/robertocjunior/quickcast.git
cd quickcast
cp .env.example .env
```

Edite o `.env` informando o seu DNS:

```env
DOMAIN=cast.seudominio.com
```

Suba os containers:

```sh
docker compose up -d
```

Acesse `https://cast.seudominio.com`.

### Opção 2 — Servidor que já possui proxy reverso (Nginx, Traefik, Caddy ou Cloudflare Tunnel)

Se você já termina TLS no seu servidor, use [`docker-compose.proxy.yml`](docker-compose.proxy.yml):

```sh
cp .env.example .env
# Edite DOMAIN=cast.seudominio.com no .env
docker compose -f docker-compose.proxy.yml up -d
```

Encaminhe o tráfego HTTPS (incluindo WebSocket `/ws`) do seu proxy para `http://127.0.0.1:8080`.

---

## Variáveis de ambiente

| Variável | Padrão | Descrição |
| --- | --- | --- |
| `DOMAIN` | *(vazio)* | Domínio DNS público (ex.: `cast.seudominio.com`) usado no link encurtado e no TLS do Caddy |
| `PUBLIC_URL` | `https://${DOMAIN}` | URL base completa para links encurtados (opcional se `DOMAIN` estiver definido) |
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

## CI/CD e Segurança

Seguindo os padrões de CI/CD de [`navi`](https://github.com/robertocjunior/navi):

- **CI (`.github/workflows/ci.yml`)**: verifica `gofmt`, `go vet`, `go test -race`, `govulncheck` e build da imagem Docker em todo push/PR.
- **Docker (`.github/workflows/docker.yml`)**: a cada push na `main`, executa testes + `govulncheck`, publica a imagem multi-arch (`linux/amd64`, `linux/arm64`) em `ghcr.io/robertocjunior/quickcast:latest` e anexa atestado de proveniência **Sigstore / SLSA**.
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
go run .
# Acesse http://localhost:8080
```

## Licença

[GNU Affero General Public License v3.0](LICENSE)
