<p align="center">Baixa vídeos do YouTube, TikTok, Instagram e X. Uso local.</p>

<img alt="Go" src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white" />
<img alt="Tailwind CSS" src="https://img.shields.io/badge/Tailwind_CSS-4-06B6D4?logo=tailwindcss&logoColor=white" />
<img alt="JavaScript" src="https://img.shields.io/badge/JavaScript-ES2022-F7DF1E?logo=javascript&logoColor=black" />
<img alt="FFmpeg" src="https://img.shields.io/badge/FFmpeg-007808?logo=ffmpeg&logoColor=white" />
<img alt="yt-dlp" src="https://img.shields.io/badge/yt--dlp-FF0000" />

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
## Estrutura

```
cmd/cuydown/          ponto de entrada
internal/downloader/  validação de link e execução do yt-dlp
internal/server/      rotas HTTP
web/tailwind.css      visual: tokens (@theme), componentes e expressões do cuy
web/static/           HTML, JS, fonte (OFL) e styles.css (gerado; não editar)
```
