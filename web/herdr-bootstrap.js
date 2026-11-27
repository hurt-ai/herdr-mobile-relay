const e = new URL(window.__HERDR_ENTRY__ || "/builds/0.27.0-525-f1f0d41e35c034b5/index.html", location);
  e.search = location.search;
  e.hash = location.hash;
  location.replace(e);
