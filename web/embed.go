package web

import "embed"

// Assets embeds the static frontend web application files.
//
//go:embed index.html style.css variants.css app.js icon.png favicon.ico
var Assets embed.FS
