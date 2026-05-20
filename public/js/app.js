(() => {
  const drawer = document.getElementById('drawer')
  const backdrop = document.getElementById('drawerBackdrop')
  const openBtn = document.getElementById('burgerBtn')
  const closeBtn = document.getElementById('drawerClose')

  if (drawer && backdrop && openBtn && closeBtn) {
    const open = () => {
      drawer.classList.add('nav-drawer--open')
      drawer.setAttribute('aria-hidden', 'false')
      backdrop.hidden = false
      openBtn.setAttribute('aria-expanded', 'true')
    }

    const close = () => {
      drawer.classList.remove('nav-drawer--open')
      drawer.setAttribute('aria-hidden', 'true')
      backdrop.hidden = true
      openBtn.setAttribute('aria-expanded', 'false')
    }

    openBtn.addEventListener('click', open)
    closeBtn.addEventListener('click', close)
    backdrop.addEventListener('click', close)
    document.addEventListener('keydown', event => {
      if (event.key === 'Escape') close()
    })
  }

  const slides = document.getElementById('news-slides')
  const prev = document.getElementById('news-prev')
  const next = document.getElementById('news-next')
  if (slides && prev && next) {
    const total = slides.children.length
    let index = 0
    let timer = null

    const show = () => {
      slides.style.transform = `translateX(-${index * 100}%)`
    }

    const start = () => {
      if (total <= 1 || timer) return
      timer = window.setInterval(() => {
        index = (index + 1) % total
        show()
      }, 3500)
    }

    const stop = () => {
      if (!timer) return
      window.clearInterval(timer)
      timer = null
    }

    prev.addEventListener('click', () => {
      index = (index - 1 + total) % total
      show()
      stop()
      start()
    })

    next.addEventListener('click', () => {
      index = (index + 1) % total
      show()
      stop()
      start()
    })

    slides.parentElement?.addEventListener('mouseenter', stop)
    slides.parentElement?.addEventListener('mouseleave', start)
    show()
    start()
  }

  const topicSelect = document.querySelector('[data-topic-select]')
  const otherTopic = document.querySelector('[data-topic-other]')
  if (topicSelect && otherTopic) {
    const sync = () => {
      otherTopic.classList.toggle('u-hidden', topicSelect.value !== 'Другое')
    }
    topicSelect.addEventListener('change', sync)
    sync()
  }

  document.querySelectorAll('.match-wrapper').forEach(wrapper => {
    const toggle = wrapper.querySelector('.match__toggle')
    const details = wrapper.querySelector('.match__details')
    if (!toggle || !details) return

    toggle.addEventListener('click', () => {
      const expanded = toggle.getAttribute('aria-expanded') === 'true'
      toggle.setAttribute('aria-expanded', String(!expanded))
      toggle.classList.toggle('btn-icon--active', !expanded)
      details.hidden = expanded
    })
  })
})()
