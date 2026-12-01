// Registers the app's service worker, for installing the app and for the
// offline page. Never while the page is being prerendered: a prerender
// must change nothing.
import { register } from "/pwa/client.mjs";

function start() {
  register({}).catch(() => {});
}

if (document.prerendering) {
  document.addEventListener("prerenderingchange", start, { once: true });
} else {
  start();
}
