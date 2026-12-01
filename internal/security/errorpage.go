package security

import (
	"html/template"
	"net/http"
)

// errorLabel je krátký nadpis chyby podle stavového kódu
func errorLabel(status int) (title, term string) {
	switch status {
	case http.StatusNotFound:
		return "Stránka nenalezena", "stránka nenalezena"
	case http.StatusTooManyRequests:
		return "Příliš mnoho požadavků", "limit požadavků překročen"
	case http.StatusForbidden, http.StatusBadRequest:
		return "Odkaz už neplatí", "odkaz neplatný nebo použitý"
	case http.StatusConflict:
		return "Účet nesedí", "účet nesouhlasí"
	}
	if status >= 500 {
		return "Něco se nepovedlo", "chyba na straně serveru"
	}
	return "Něco se nepovedlo", "požadavek se nepodařil"
}

// ErrorPage vrati srozumitelnou chybovou stranku ve stylu uvodni stranky misto holeho textu
func ErrorPage(w http.ResponseWriter, status int, text string) {
	ErrorPageRetry(w, status, text, "")
}

// ErrorPageRetry je ErrorPage navic s tlacitkem "Zkusit znovu" (retryURL), pokud je zadane
func ErrorPageRetry(w http.ResponseWriter, status int, text, retryURL string) {
	title, term := errorLabel(status)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_ = errorTemplate.Execute(w, map[string]interface{}{"Text": text, "Status": status, "Title": title, "Term": term, "Retry": retryURL})
}

var errorTemplate = template.Must(template.New("error").Parse(`<!DOCTYPE html>
<html lang="cs"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{{.Title}}</title>
<style>
@font-face{font-family:'TUL Mono';src:url('/static/fonts/TULMono-Regular.woff2') format('woff2');font-weight:400 500;font-display:swap}
@font-face{font-family:'TUL Mono';src:url('/static/fonts/TULMono-Bold.woff2') format('woff2');font-weight:600 800;font-display:swap}
@font-face{font-family:'Inter';src:url('/static/fonts/Inter-Regular.woff2') format('woff2');font-weight:400 500;font-display:swap}
@font-face{font-family:'Inter';src:url('/static/fonts/Inter-Bold.woff2') format('woff2');font-weight:600 800;font-display:swap}
:root{--bg:#f1f1f1;--ink:#424242;--muted:#595758;--orange:#ea7603;--soft:#fdebd9;--mono:'TUL Mono',ui-monospace,monospace}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;background:var(--bg);color:var(--ink);font:1rem/1.6 Inter,system-ui,sans-serif;position:relative;overflow:hidden}
.brand{position:absolute;top:1.4rem;left:1.6rem;font:500 .72rem/1.3 var(--mono);letter-spacing:.08em;text-transform:uppercase;color:var(--orange)}
.circuit{position:absolute;top:0;right:0;width:min(40rem,85vw);height:40vh;-webkit-mask-image:linear-gradient(to left,#000 35%,transparent 100%);mask-image:linear-gradient(to left,#000 35%,transparent 100%)}
.circuit path{fill:none;stroke:var(--orange);stroke-width:2;stroke-linecap:round;stroke-linejoin:round}
.circuit circle{fill:var(--bg);stroke:var(--orange);stroke-width:2}
.circuit .cut{stroke-dasharray:2 9;opacity:.8}
main{position:relative;min-height:100vh;display:flex;flex-direction:column;justify-content:center;max-width:46rem;margin:0 auto;padding:5rem 1.6rem 3rem}
.code{font:700 clamp(4.5rem,18vw,9rem)/.9 var(--mono);letter-spacing:-.05em;color:transparent;-webkit-text-stroke:2px var(--orange);margin:0 0 .6rem}
h1{font:700 clamp(1.8rem,5vw,3rem)/1.1 var(--mono);letter-spacing:-.035em;margin:0 0 1rem;text-transform:uppercase}
h1 span{background-image:linear-gradient(transparent 66%,rgba(236,122,28,.38) 66% 92%,transparent 92%)}
.lead{max-width:34rem;margin:0 0 1.4rem;color:var(--muted)}
.term{font:400 .85rem/1.9 var(--mono);letter-spacing:.06em;text-transform:uppercase;color:var(--muted);margin:0 0 1.8rem;padding:.8rem 1rem;background:#fff;border-left:3px solid var(--orange);border-radius:0 .4rem .4rem 0;max-width:34rem}
.term b{color:var(--ink);font-weight:600}
.cursor{display:inline-block;width:.55em;height:1.05em;background:var(--orange);vertical-align:-.2em;margin-left:.25rem;border-radius:1px;animation:blink 1.1s steps(1) infinite}
@keyframes blink{50%{opacity:0}}
.actions{display:flex;flex-wrap:wrap;gap:.7rem}
.btn.go{background:var(--orange)}
.btn.go:hover{background:#c96402}
.btn{display:inline-flex;align-items:center;gap:.6rem;padding:.8rem 1.3rem;border-radius:.5rem;background:#3d3d3d;color:#fff;text-decoration:none;font-weight:600;transition:transform .15s,background .15s}
.btn:hover{background:var(--orange);transform:translateY(-1px)}
@media (prefers-reduced-motion:reduce){.cursor{animation:none}}
</style></head><body>
<div class="brand">Fakulta mechatroniky,<br>informatiky a mezioborových<br>studií TUL</div>
<svg class="circuit" viewBox="0 0 640 260" aria-hidden="true"><path d="M640 40H470l-40 40H300"/><circle cx="292" cy="80" r="7"/><path class="cut" d="M285 80H250"/><path d="M640 130H540l-30 30H420"/><circle cx="412" cy="160" r="7"/><path d="M640 200H560"/><circle cx="552" cy="200" r="7"/></svg>
<main>
<p class="code" aria-hidden="true">{{.Status}}</p>
<h1><span>{{.Title}}</span></h1>
<p class="lead">{{.Text}}</p>
<p class="term">&gt; požadavek … <b>chyba {{.Status}}</b><br>&gt; <b>{{.Term}}</b><span class="cursor" aria-hidden="true"></span></p>
<div class="actions">{{if .Retry}}<a class="btn go" href="{{.Retry}}">Zkusit znovu</a>{{end}}<a class="btn" href="/">Zpět na začátek<svg width="18" height="12" viewBox="0 0 18 12" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M1 6h15M11 1l5 5-5 5"/></svg></a></div>
</main>
</body></html>`))
