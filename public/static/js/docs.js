(function () {
  'use strict';

  // Scroll container for center-column scrolling (desktop doc pages)
  var articleEl = document.querySelector('.docs-article');

  // Sidebar toggle
  var toggle = document.getElementById('docs-sidebar-toggle');
  var sidebar = document.getElementById('docs-sidebar');

  if (toggle && sidebar) {
    toggle.addEventListener('click', function () {
      sidebar.classList.toggle('is-open');
    });

    document.addEventListener('click', function (e) {
      if (window.innerWidth > 1024) return;
      if (sidebar.classList.contains('is-open') &&
          !sidebar.contains(e.target) &&
          !toggle.contains(e.target)) {
        sidebar.classList.remove('is-open');
      }
    });

    sidebar.querySelectorAll('a').forEach(function (link) {
      link.addEventListener('click', function () {
        if (window.innerWidth <= 1024) {
          sidebar.classList.remove('is-open');
        }
      });
    });

    // Scroll sidebar to show current page link
    var currentLink = sidebar.querySelector('.is-current');
    if (currentLink) {
      currentLink.scrollIntoView({ block: 'center', behavior: 'auto' });
    }

    // Sidebar Search Trigger
    var searchTrigger = document.getElementById('sidebar-search-trigger');
    if (searchTrigger) {
      searchTrigger.addEventListener('click', function() {
        var globalSearchToggle = document.querySelector('.search-toggle') || document.querySelector('[data-search-toggle]');
        if (globalSearchToggle) {
          globalSearchToggle.click();
        } else {
          document.dispatchEvent(new KeyboardEvent('keydown', {
            key: '/',
            keyCode: 191,
            bubbles: true
          }));
        }
      });
    }
  }

  // Theme Toggle Bridge (works on both home page and doc pages)
  var themeToggles = document.querySelectorAll('.docs-theme-toggle, .nav-theme-toggle');
  var engineToggle = document.getElementById('theme-toggle');
  if (themeToggles.length > 0 && engineToggle) {
    themeToggles.forEach(function(btn) {
      btn.addEventListener('click', function() {
        engineToggle.click();
      });
    });
  }

  // Reading Progress Bar
  var progressBar = document.getElementById('reading-progress');
  if (progressBar) {
    (articleEl || document).addEventListener('scroll', function() {
      var el = articleEl || document.documentElement;
      var scrollTop = el.scrollTop;
      var scrollHeight = el.scrollHeight - el.clientHeight;
      var scrolled = scrollHeight > 0 ? (scrollTop / scrollHeight) * 100 : 0;
      progressBar.style.width = scrolled + "%";
    }, { passive: true });
  }

  // Sidebar scroll-follow: keep current page link visible
  (function() {
    var sidebarBody = document.querySelector('.docs-sidebar-body');
    if (!sidebarBody) return;
    var currentLink = sidebarBody.querySelector('.is-current');
    if (!currentLink) return;

    var headings = [];
    document.querySelectorAll('.docs-article h2, .docs-article h3').forEach(function(el) {
      if (el.id) headings.push({ el: el });
    });

    if (headings.length === 0) {
      // No headings — just ensure current link stays visible
      var sidebarRect = sidebarBody.getBoundingClientRect();
      var linkRect = currentLink.getBoundingClientRect();
      if (linkRect.top < sidebarRect.top || linkRect.bottom > sidebarRect.bottom) {
        currentLink.scrollIntoView({ block: 'center', behavior: 'auto' });
      }
      return;
    }

    var lastManual = 0;
    sidebarBody.addEventListener('scroll', function() { lastManual = Date.now(); }, { passive: true });

    function follow() {
      if (Date.now() - lastManual < 1500) return;
      var scrollPos = (articleEl ? articleEl.scrollTop : window.scrollY) + 120;
      var active = headings[0];
      for (var i = 0; i < headings.length; i++) {
        if (headings[i].el.offsetTop <= scrollPos) active = headings[i];
      }

      // Re-scroll sidebar if current link is out of view
      var sb = sidebarBody.getBoundingClientRect();
      var lr = currentLink.getBoundingClientRect();
      if (lr.top < sb.top || lr.bottom > sb.bottom) {
        currentLink.scrollIntoView({ block: 'center', behavior: 'smooth' });
      }
    }

    var ticking = false;
    (articleEl || window).addEventListener('scroll', function() {
      if (!ticking) { requestAnimationFrame(function() { follow(); ticking = false; }); ticking = true; }
    }, { passive: true });
  })();

  // TOC active section highlighting
  var tocLinks = document.querySelectorAll('.docs-toc-item a');
  if (tocLinks.length > 0) {
    var headings = [];
    tocLinks.forEach(function (link) {
      var id = link.getAttribute('href').slice(1);
      var el = document.getElementById(id);
      if (el) headings.push({ id: id, el: el, link: link });
    });

    if (headings.length > 0) {
      var tocArticle = articleEl;

      function onScroll() {
        var current = headings[0] ? headings[0].id : null;
        var scrollPos = (tocArticle ? tocArticle.scrollTop : window.scrollY) + 120;
        
        for (var i = 0; i < headings.length; i++) {
          if (headings[i].el.offsetTop <= scrollPos) {
            current = headings[i].id;
          }
        }
        
        tocLinks.forEach(function (link) {
          link.classList.remove('is-active');
          if (link.getAttribute('href') === '#' + current) {
            link.classList.add('is-active');
          }
        });

        // Sync mobile TOC
        var mobileTocLinks = document.querySelectorAll('.docs-mobile-toc-drawer .docs-toc-item a');
        mobileTocLinks.forEach(function (link) {
          link.classList.remove('is-active');
          if (link.getAttribute('href') === '#' + current) {
            link.classList.add('is-active');
          }
        });
      }

      (tocArticle || window).addEventListener('scroll', onScroll, { passive: true });
      onScroll();
    }
  }

  // Tabs
  var tabsContainers = document.querySelectorAll('.tabs');
  tabsContainers.forEach(function (container) {
    var panels = container.querySelectorAll('.tabs-panel');
    if (panels.length === 0) return;

    var nav = document.createElement('div');
    nav.className = 'tabs-nav';
    nav.setAttribute('role', 'tablist');

    panels.forEach(function (panel, i) {
      var name = panel.getAttribute('data-tab-name') || 'Tab ' + (i + 1);
      var btn = document.createElement('button');
      btn.className = 'tabs-nav-btn' + (i === 0 ? ' is-active' : '');
      btn.setAttribute('role', 'tab');
      btn.textContent = name;
      btn.addEventListener('click', function () {
        nav.querySelectorAll('.is-active').forEach(function (el) { el.classList.remove('is-active'); });
        panels.forEach(function (p) { p.classList.remove('is-active'); });
        btn.classList.add('is-active');
        panel.classList.add('is-active');
      });
      nav.appendChild(btn);
    });

    container.insertBefore(nav, container.firstChild);
    if (panels[0]) panels[0].classList.add('is-active');
  });

  // Mobile TOC
  (function () {
    var tocFloatBtn = document.getElementById('docs-mobile-toc-btn');
    var drawer = document.getElementById('docs-mobile-toc-drawer');
    var overlay = document.getElementById('docs-mobile-toc-overlay');
    var closeBtn = document.getElementById('docs-mobile-toc-close');
    var tocInDrawer = drawer ? drawer.querySelectorAll('.docs-toc-item a') : [];
    if (!tocFloatBtn || !drawer || !overlay || tocInDrawer.length === 0) return;

    function openToc() {
      overlay.classList.add('is-open');
      drawer.classList.add('is-open');
      document.body.style.overflow = 'hidden';
    }

    function closeToc() {
      overlay.classList.remove('is-open');
      drawer.classList.remove('is-open');
      document.body.style.overflow = '';
    }

    tocFloatBtn.addEventListener('click', openToc);
    if (closeBtn) closeBtn.addEventListener('click', closeToc);
    overlay.addEventListener('click', closeToc);
    tocInDrawer.forEach(function (link) {
      link.addEventListener('click', closeToc);
    });
  })();

  // Image zoom
  (function () {
    var imgs = document.querySelectorAll('.docs-article .prose img');
    if (imgs.length === 0) return;

    var overlay = document.createElement('div');
    overlay.className = 'img-lightbox-overlay';
    overlay.addEventListener('click', function () {
      overlay.classList.remove('is-open');
      setTimeout(function () { overlay.innerHTML = ''; }, 300);
    });

    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape' && overlay.classList.contains('is-open')) {
        overlay.classList.remove('is-open');
        setTimeout(function () { overlay.innerHTML = ''; }, 300);
      }
    });

    document.body.appendChild(overlay);

    imgs.forEach(function (img) {
      img.addEventListener('click', function (e) {
        e.stopPropagation();
        var clone = img.cloneNode(true);
        clone.style.cursor = 'zoom-out';
        overlay.innerHTML = '';
        overlay.appendChild(clone);
        overlay.classList.add('is-open');
      });
    });
  })();

  // Heading anchor copy-to-clipboard
  (function () {
    var anchors = document.querySelectorAll('.docs-article .heading-anchor');
    if (anchors.length === 0) return;

    anchors.forEach(function (anchor) {
      anchor.addEventListener('click', function (e) {
        e.preventDefault();
        var href = anchor.getAttribute('href');
        var url = window.location.origin + window.location.pathname + href;

        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(url).then(function () {
            showCopiedToast(anchor);
          });
        } else {
          showCopiedToast(anchor);
        }
      });
    });

    function showCopiedToast(el) {
      var existing = el.querySelector('.anchor-copied-toast');
      if (!existing) {
        var toast = document.createElement('span');
        toast.className = 'anchor-copied-toast';
        toast.textContent = 'Copied!';
        el.appendChild(toast);
        existing = toast;
      }
      existing.classList.add('is-visible');
      setTimeout(function () { existing.classList.remove('is-visible'); }, 1500);
    }
  })();

  // Tab URL hash sync
  (function () {
    var initialHash = window.location.hash;
    if (initialHash && initialHash.indexOf('tab-') === 0) {
      var tabName = initialHash.replace('#tab-', '');
      var tabsContainers2 = document.querySelectorAll('.tabs');
      tabsContainers2.forEach(function (container) {
        var btns = container.querySelectorAll('.tabs-nav-btn');
        for (var i = 0; i < btns.length; i++) {
          var btnLabel = btns[i].textContent.trim().toLowerCase().replace(/\s+/g, '-');
          if (btnLabel === tabName) {
            btns[i].click();
            break;
          }
        }
      });
    }

    // Update hash on tab click
    document.addEventListener('click', function (e) {
      var btn = e.target.closest('.tabs-nav-btn');
      if (btn) {
        var label = btn.textContent.trim().toLowerCase().replace(/\s+/g, '-');
        var container = btn.closest('.tabs');
        if (container) {
          var scrollContainer = document.querySelector('.docs-article') || window;
          var containerRect = container.getBoundingClientRect();
          var offset = window.innerHeight < 768 ? 60 : 120;
          history.replaceState(null, '', '#tab-' + label);
        }
      }
    });
  })();

  // Sidebar inline filter
  (function () {
    var filterInput = document.getElementById('sidebar-filter');
    if (!filterInput) return;
    var sidebarBody = document.querySelector('.docs-sidebar-body');
    if (!sidebarBody) return;

    filterInput.addEventListener('input', function () {
      var query = filterInput.value.trim().toLowerCase();
      var items = sidebarBody.querySelectorAll('.sidebar-page, .sidebar-section');

      items.forEach(function (item) {
        var link = item.querySelector('a');
        if (!link) return;
        var text = link.textContent.trim().toLowerCase();

        if (!query || text.indexOf(query) !== -1) {
          item.classList.remove('sidebar-tree-item--hidden');
        } else {
          item.classList.add('sidebar-tree-item--hidden');
        }
      });

      // Show sections if any child is visible
      var sections = sidebarBody.querySelectorAll('.sidebar-section');
      sections.forEach(function (section) {
        var visibleChildren = section.querySelectorAll('.sidebar-page:not(.sidebar-tree-item--hidden), .sidebar-section:not(.sidebar-tree-item--hidden)');
        if (visibleChildren.length > 0) {
          section.classList.remove('sidebar-tree-item--hidden');
        }
      });
    });
  })();

  // Back to top
  (function () {
    var btn = document.getElementById('docs-back-to-top');
    if (!btn) return;

    var scrollThreshold = 400;
    var ticking2 = false;
    var bttTarget = articleEl || window;

    (bttTarget === window ? window : bttTarget).addEventListener('scroll', function () {
      if (!ticking2) {
        requestAnimationFrame(function () {
          var scrollPos = bttTarget === window ? window.scrollY : bttTarget.scrollTop;
          if (scrollPos > scrollThreshold) {
            btn.classList.add('is-visible');
          } else {
            btn.classList.remove('is-visible');
          }
          ticking2 = false;
        });
        ticking2 = true;
      }
    }, { passive: true });

    btn.addEventListener('click', function () {
      if (articleEl) {
        articleEl.scrollTo({ top: 0, behavior: 'smooth' });
      } else {
        window.scrollTo({ top: 0, behavior: 'smooth' });
      }
    });
  })();
})();
