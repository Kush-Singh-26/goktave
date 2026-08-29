(function() {
  var reveals = document.querySelectorAll('.landing-page .reveal');
  var observer = new IntersectionObserver(function(entries) {
    entries.forEach(function(e) {
      if (e.isIntersecting) {
        e.target.classList.add('visible');
        observer.unobserve(e.target);
      }
    });
  }, { threshold: 0.1, rootMargin: '0px 0px -40px 0px' });
  reveals.forEach(function(el) { observer.observe(el); });
})();

(function() {
  var navToggle = document.querySelector('.nav-theme-toggle');
  var engineToggle = document.getElementById('theme-toggle');
  if (navToggle && engineToggle) {
    navToggle.addEventListener('click', function() { engineToggle.click(); });
  }
})();

(function() {
  var carousel = document.getElementById('productCarousel');
  if (!carousel) return;
  var slides = carousel.querySelectorAll('.carousel-slide');
  var dotsEl = carousel.querySelector('.carousel-dots');
  if (!slides.length || !dotsEl) return;
  var current = 0, timer, running = false;

  slides.forEach(function(_, i) {
    var dot = document.createElement('span');
    dot.className = 'carousel-dot' + (i === 0 ? ' active' : '');
    dot.addEventListener('click', function() { goTo(i); });
    dotsEl.appendChild(dot);
  });

  function goTo(idx) {
    slides[current].classList.remove('active');
    dotsEl.children[current].classList.remove('active');
    current = idx;
    slides[current].classList.add('active');
    dotsEl.children[current].classList.add('active');
  }

  function next() { goTo((current + 1) % slides.length); }
  function start() { if (running) return; running = true; timer = setInterval(next, 4500); }
  function stop() { clearInterval(timer); timer = null; running = false; }

  carousel.addEventListener('mouseenter', stop);
  carousel.addEventListener('mouseleave', start);
  setTimeout(start, 1500);
})();

(function() {
  var hamburger = document.querySelector('.nav-hamburger');
  var navLinks = document.querySelector('.nav-links');
  if (!hamburger || !navLinks) return;
  hamburger.addEventListener('click', function() {
    navLinks.classList.toggle('is-open');
    hamburger.classList.toggle('is-active');
  });
  navLinks.querySelectorAll('a').forEach(function(link) {
    link.addEventListener('click', function() {
      navLinks.classList.remove('is-open');
      hamburger.classList.remove('is-active');
    });
  });
  document.addEventListener('click', function(e) {
    if (!navLinks.classList.contains('is-open')) return;
    if (!navLinks.contains(e.target) && !hamburger.contains(e.target)) {
      navLinks.classList.remove('is-open');
      hamburger.classList.remove('is-active');
    }
  });
})();

(function() {
  function copyInstall(el) {
    var cmd = document.getElementById('installCmd').textContent;
    navigator.clipboard.writeText(cmd).then(function() {
      var btn = document.getElementById('copyBtn');
      btn.textContent = 'copied!';
      btn.style.color = '#28c840';
      btn.style.borderColor = '#28c840';
      setTimeout(function() {
        btn.textContent = 'copy';
        btn.style.color = '';
        btn.style.borderColor = '';
      }, 2000);
    });
  }
  window.copyInstall = copyInstall;
})();


