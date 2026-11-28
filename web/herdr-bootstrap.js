const e = new URL(window.__HERDR_ENTRY__ || "/builds/0.27.0-528-528801b3e6b0fd15/index.html", location);
  e.search = location.search;
  e.hash = location.hash;
  location.replace(e);
