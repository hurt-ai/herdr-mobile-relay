const e = new URL(window.__HERDR_ENTRY__ || "/builds/0.27.0-524-38712318b72eee5b/index.html", location);
  e.search = location.search;
  e.hash = location.hash;
  location.replace(e);
