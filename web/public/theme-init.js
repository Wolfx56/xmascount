;(() => {
  try {
    const stored = localStorage.getItem('xmascount-theme')
    const dark = stored
      ? stored === 'dark'
      : window.matchMedia('(prefers-color-scheme: dark)').matches
    if (dark) document.documentElement.classList.add('dark')
  } catch {
    /* ignore */
  }
})()
