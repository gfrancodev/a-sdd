// The current view as one static HTML file: the rendered content and the stylesheets, with no
// script at all. Its content security policy allows only the inline style, by hash.
// For a full interactive report use `asdd studio export` (or studio/mock/export_snapshot.py).

import { download, slug } from './download.js';

async function sha256(text) {
  const digest = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text));
  return btoa(String.fromCharCode(...new Uint8Array(digest)));
}

function styles() {
  const rules = [];
  for (const sheet of document.styleSheets) {
    if (sheet.media.mediaText && !matchMedia(sheet.media.mediaText).matches) continue;
    try {
      for (const rule of sheet.cssRules) if (!(rule instanceof CSSFontFaceRule)) rules.push(rule.cssText);
    } catch {
      // A sheet the page cannot read is skipped.
    }
  }
  return rules.join('\n');
}

export async function exportHtml(title) {
  const main = document.getElementById('main').cloneNode(true);
  for (const node of main.querySelectorAll('form, button, input, select, textarea, .page-actions, .viewer-actions')) node.remove();
  for (const details of main.querySelectorAll('details')) details.setAttribute('open', '');
  for (const node of main.querySelectorAll('[tabindex]')) node.removeAttribute('tabindex');
  const css = styles();
  const hash = await sha256(css);
  const stamp = new Date().toISOString().replace('T', ' ').slice(0, 19);
  const policy = `default-src 'none'; style-src 'sha256-${hash}'; img-src data:; base-uri 'none'; form-action 'none'`;
  const page = [
    '<!DOCTYPE html>',
    `<html lang="en" data-theme="${document.documentElement.dataset.theme ?? 'system'}">`,
    '<head>',
    '<meta charset="utf-8">',
    `<meta http-equiv="Content-Security-Policy" content="${policy}">`,
    '<meta name="viewport" content="width=device-width, initial-scale=1">',
    `<title>${title.replace(/[<&]/g, '')} (A-SDD Studio export)</title>`,
    `<style>${css}</style>`,
    '</head>',
    '<body class="export">',
    `<main class="main" id="main">${new XMLSerializer().serializeToString(main).replace(/^<main[^>]*>|<\/main>$/g, '')}</main>`,
    `<footer class="main muted small">Exported from A-SDD Studio on ${stamp} UTC. Static copy: values are as they were at export time.</footer>`,
    '</body>',
    '</html>',
  ].join('\n');
  download(`${slug(title)}.html`, page, 'text/html');
}
