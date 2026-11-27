(function () {
  const host = window.location.hostname || 'localhost';
  const apiBase = 'http://' + host + ':8080/api';
  const loginUrl = new URL('../login_sim_dewa_gym/code.html', window.location.href).href;
  const ownerPagePaths = [
    'dasbor_laporan_pemilik/code.html',
    'buku_keuangan_promosi/code.html',
    'pengguna_pengaturan/code.html'
  ];

  function showGate(title, message, retry) {
    const main = document.createElement('main');
    main.className = 'min-h-screen flex items-center justify-center bg-light-surface p-gutter-lg';
    const panel = document.createElement('section');
    panel.className = 'max-w-lg w-full bg-light-surface-container-lowest border border-light-outline-variant rounded-lg p-gutter-xl shadow-sm';
    const heading = document.createElement('h1');
    heading.className = 'font-headline text-headline-lg text-light-on-surface mb-gutter-sm';
    heading.textContent = title;
    const description = document.createElement('p');
    description.className = 'font-body text-body-md text-light-on-surface-variant mb-gutter-lg';
    description.textContent = message;
    panel.append(heading, description);

    if (retry) {
      const retryButton = document.createElement('button');
      retryButton.type = 'button';
      retryButton.className = 'min-h-[44px] px-gutter-lg rounded-full bg-light-primary text-light-on-primary font-label text-label-lg';
      retryButton.textContent = 'Coba lagi';
      retryButton.addEventListener('click', function () {
        window.location.reload();
      });
      panel.append(retryButton);
    } else {
      const loginLink = document.createElement('a');
      loginLink.href = loginUrl;
      loginLink.className = 'inline-flex min-h-[44px] items-center px-gutter-lg rounded-full bg-light-primary text-light-on-primary font-label text-label-lg';
      loginLink.textContent = 'Kembali ke login';
      panel.append(loginLink);
    }

    main.append(panel);
    document.body.replaceChildren(main);
  }

  async function apiRequest(path, options) {
    const requestOptions = Object.assign({}, options || {}, { credentials: 'include' });
    const response = await fetch(apiBase + path, requestOptions);
    if (response.status === 401) {
      window.location.replace(loginUrl);
      const error = new Error('Sesi login tidak valid.');
      error.authHandled = true;
      throw error;
    }
    if (response.status === 403) {
      showGate('Tidak punya akses', 'Akun Anda tidak memiliki izin untuk membuka fitur ini.', false);
      const error = new Error('Akses ditolak.');
      error.authHandled = true;
      throw error;
    }
    return response;
  }

  window.SIM_API = { request: apiRequest, baseURL: apiBase };

  document.querySelectorAll('[data-auth-logout]').forEach(function (link) {
    link.addEventListener('click', async function (event) {
      event.preventDefault();
      try {
        const response = await apiRequest('/logout', { method: 'POST' });
        if (!response.ok) {
          throw new Error('Server menolak permintaan logout.');
        }
        window.location.replace(loginUrl);
      } catch (error) {
        if (!error.authHandled) {
          showGate('Logout gagal', 'Tidak dapat mengakhiri sesi. Periksa koneksi backend lalu coba lagi.', true);
        }
      }
    });
  });

  apiRequest('/session')
    .then(function (response) {
      if (!response.ok) {
        throw new Error('Backend mengembalikan status ' + response.status + '.');
      }
      return response.json();
    })
    .then(function (data) {
      if (!data.user || (data.user.peran !== 'petugas' && data.user.peran !== 'pemilik')) {
        throw new Error('Data sesi dari server tidak valid.');
      }

      const user = data.user;
      const roleLabel = user.peran === 'pemilik' ? 'Pemilik' : 'Petugas';
      document.querySelectorAll('[data-auth-user], #active-user-name').forEach(function (element) {
        element.textContent = user.nama;
      });
      document.querySelectorAll('[data-auth-role], #active-user-role').forEach(function (element) {
        element.textContent = 'Peran: ' + roleLabel;
      });
      document.querySelectorAll('[data-owner-only]').forEach(function (element) {
        element.classList.toggle('hidden', user.peran !== 'pemilik');
      });

      document.querySelectorAll('nav a[href]').forEach(function (link) {
        const href = link.getAttribute('href') || '';
        if (ownerPagePaths.some(function (path) { return href.indexOf(path) !== -1; })) {
          link.setAttribute('data-role-required', 'pemilik');
        }
      });
      document.querySelectorAll('[data-role-required="pemilik"]').forEach(function (element) {
        element.classList.toggle('hidden', user.peran !== 'pemilik');
      });

      const requiredRole = document.body.getAttribute('data-required-role');
      if (requiredRole && user.peran !== requiredRole) {
        showGate('Tidak punya akses', 'Halaman ini hanya dapat dibuka oleh pemilik gym.', false);
      }
    })
    .catch(function (error) {
      if (!error.authHandled) {
        showGate(
          'Backend tidak dapat dihubungi',
          'Pastikan backend berjalan di port 8080, lalu coba muat ulang halaman.',
          true
        );
      }
    });
})();
