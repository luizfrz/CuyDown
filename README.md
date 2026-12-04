# cuyDown

O cuyDown é um site que roda no seu computador e baixa vídeos do YouTube, TikTok, Instagram e X: você cola o link, o porquinho-da-índia mastiga e o MP4 vai para os seus downloads. Sem anúncios e sem cadastro.

O servidor em Go usa o yt-dlp e o FFmpeg. Feito para uso local; baixe apenas conteúdo que você tenha permissão para usar.

<img alt="Go" src="https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white" />
<img alt="Tailwind CSS" src="https://img.shields.io/badge/Tailwind_CSS-4-06B6D4?logo=tailwindcss&logoColor=white" />
<img alt="JavaScript" src="https://img.shields.io/badge/JavaScript-ES2022-F7DF1E?logo=javascript&logoColor=black" />
<img alt="FFmpeg" src="https://img.shields.io/badge/FFmpeg-007808?logo=ffmpeg&logoColor=white" />
<img alt="yt-dlp" src="https://img.shields.io/badge/yt--dlp-FF0000" />

## Requisitos

| Ferramenta | Versão | Para quê | Instalação |
|------------|--------|----------|------------|
| Go | 1.22+ | servidor | [go.dev/doc/install](https://go.dev/doc/install) |
| Node.js | 22+ | compilar o Tailwind e baixar do YouTube | [nodejs.org](https://nodejs.org/en/download) |
| Make | qualquer | rodar os comandos | `sudo apt install make` |
| FFmpeg | qualquer | juntar vídeo e áudio | `sudo apt install ffmpeg` |
| uv | qualquer | instalar o yt-dlp | [docs.astral.sh/uv](https://docs.astral.sh/uv/getting-started/installation/) |
| yt-dlp | recente | baixar os vídeos | `uv tool install "yt-dlp[default]"` |

Os comandos `apt` valem para Ubuntu, Debian e derivados. Não instale o yt-dlp pelo `apt`: a versão é antiga.

Confira se está tudo no `PATH`:

```bash
go version && node --version && make --version && ffmpeg -version && yt-dlp --version
```

## Comandos

```bash
make run     # compila o CSS e sobe em http://localhost:8000 (outra porta: PORT=9000 make run)
make build   # gera bin/cuydown com o site embutido
make test
```
## Estrutura

```
cmd/cuydown/          ponto de entrada
downloader/           validação de link e execução do yt-dlp
server/               rotas HTTP
embed.go              embute static/ no binário
styles/main.css       fonte do Tailwind: tokens, componentes e expressões do cuy
static/index.html     página
static/assets/        js/, fonts/ (OFL) e css/ (gerado; não editar)
```
