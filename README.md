# projetoServidor

Servidor de arquivos caseiro (estilo OneDrive): login, arquivos separados por usuário, pastas, upload/download. Roda num PC Linux com HD local; interface web instalável no celular (PWA).

## Estrutura

```
cmd/servidor/      ponto de entrada (main.go)
internal/db/       SQLite: conexão e tabelas
internal/auth/     login, hash de senha, sessões
internal/arquivos/ upload, download, pastas
web/               interface (HTML/CSS/JS)
dados/             banco e arquivos enviados (criado ao rodar, fora do git)
```

## Rodar no Windows

```
go run ./cmd/servidor
```
Abra http://localhost:8080

## Gerar para o Linux (servidor)

PowerShell:
```
$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o servidor ./cmd/servidor
```

## Roteiro

1. Banco: tabelas `users` e `nodes` (arquivos/pastas com dono e pasta-pai)
2. Login: senha com bcrypt, sessão em cookie
3. Listar, criar pasta, upload, download
4. Interface web
5. PWA (manifest + service worker)
6. Rodar no Linux como serviço (systemd)
