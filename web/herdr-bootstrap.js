const e = new URL(window.__HERDR_ENTRY__ || "/builds/0.27.0-526-315f94df8738ad38/index.html", location);
  e.search = location.search;
  e.hash = location.hash;
  location.replace(e);
