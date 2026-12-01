# cuyDown  

Baixa vídeos do YouTube, TikTok, Instagram e X. Go + Tailwind CSS. Uso local.

## Requisitos

- Go 1.22+ (https://go.dev/doc/install)
- Node.js 22+ (compila o Tailwind; o yt-dlp também usa para o YouTube)
- ffmpeg: `sudo apt install ffmpeg`
- yt-dlp recente (o do apt é antigo): `uv tool install "yt-dlp[default]"`

## Comandos

```bash
make run     # compila o CSS e sobe em http://localhost:8000 (outra porta: PORT=9000 make run)
make build   # gera bin/cuydown com o site embutido
make test
```

Se uma plataforma parar de funcionar: `uv tool upgrade yt-dlp`.

## Estrutura

```
cmd/cuydown/          ponto de entrada
internal/downloader/  validação de link e execução do yt-dlp
internal/server/      rotas HTTP
web/tailwind.css      visual: tokens (@theme), componentes e expressões do cuy
web/static/           HTML, JS, fonte (OFL) e styles.css (gerado; não editar)
```
