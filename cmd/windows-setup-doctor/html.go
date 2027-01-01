package main

import "html/template"

var htmlReport = template.Must(template.New("report").Funcs(template.FuncMap{
	"safe":         safe,
	"requirements": nodeRequirements,
}).Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">
<title>Windows Setup Doctor</title>
<style>
body { color: #16263a; background: white; max-width: 56rem; margin: auto; padding: 1rem; font: 1rem/1.5 system-ui, sans-serif; overflow-wrap: anywhere }
article { border-left: .25rem solid #31708d; padding-left: 1rem; break-inside: avoid }
article.warning { border-color: #a75c09 }
article.error { border-color: #a32222 }
h3, p { margin: .4rem 0 }
table { width: 100%; border-collapse: collapse }
th, td { padding: .5rem; text-align: left; vertical-align: top; border-bottom: 1px solid #ccd4dc }
</style>
</head>
<body>
<main>
<h1>Windows Setup Doctor</h1>
<p>Workspace: <code>{{safe .Workspace}}</code></p>
<p>Platform: {{safe .Platform}} ({{safe .Architecture}}) · PATH source: {{safe .Source}}</p>
<h2>Findings</h2>
{{range .Findings}}
<article class="{{safe .Severity}}">
<h3>{{safe .Severity}} · {{safe .Title}}</h3>
<code>{{safe .Code}}</code>
<p>{{safe .Detail}}</p>
<p><strong>Next:</strong> {{safe .Fix}}</p>
</article>
{{else}}
<p>No findings in the checks performed.</p>
{{end}}
<h2>Tools</h2>
<table>
<thead><tr><th>Tool</th><th>Resolved path</th><th>Version</th></tr></thead>
<tbody>
{{range .Tools}}
<tr><th scope="row">{{safe .Name}}</th>
<td>{{if .Path}}<code>{{safe .Path}}</code>{{else}}not found{{end}}</td>
<td>{{if .Version}}{{safe .Version}} ({{safe .Evidence}}){{end}}</td></tr>
{{end}}
</tbody>
</table>
{{with requirements .Node}}
<h2>Project Node requirements</h2>
<table>
{{range .}}
<tr><th scope="row">{{.Label}}</th><td><code>{{safe .Value}}</code></td></tr>
{{end}}
</table>
{{end}}
</main>
</body>
</html>
`))
