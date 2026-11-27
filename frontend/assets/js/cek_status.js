(function () {
  const searchForm = document.getElementById('search-form');
  const searchInput = document.getElementById('search-input');
  const matchBox = document.getElementById('multi-match-box');
  const matchCount = document.getElementById('match-count');
  const matchList = document.getElementById('match-list');
  const resultCard = document.getElementById('member-result-card');
  const memberName = document.getElementById('res-nama');
  const memberPhone = document.getElementById('res-tel');
  const memberBadge = document.getElementById('res-badge');
  const memberBadgeIcon = document.getElementById('res-badge-icon');
  const memberBadgeText = document.getElementById('res-badge-text');
  const memberPackage = document.getElementById('res-paket');
  const membershipStart = document.getElementById('res-mulai');
  const membershipEnd = document.getElementById('res-berakhir');
  const expiredHint = document.getElementById('expired-hint');
  const visitButton = document.getElementById('btn-kunjungan');
  const renewalButton = document.getElementById('btn-perpanjang');
  const dailyButton = document.getElementById('btn-harian');
  const dailyButtonLabel = document.getElementById('daily-button-label');
  const toast = document.getElementById('toast-box');
  const toastText = document.getElementById('toast-text');
  const modal = document.getElementById('confirm-modal');
  const modalTitle = document.getElementById('modal-title');
  const modalDescription = document.getElementById('modal-desc');
  const modalMethodWrap = document.getElementById('modal-method-wrap');
  const renewalFields = document.getElementById('modal-renewal-fields');
  const renewalPackage = document.getElementById('modal-paket');
  const renewalPromotion = document.getElementById('modal-promo');
  const renewalSummary = document.getElementById('modal-renewal-summary');
  const renewalReceipt = document.getElementById('modal-receipt');
  const renewalReceiptText = document.getElementById('modal-receipt-text');
  const modalCancel = document.getElementById('modal-cancel');
  const modalConfirm = document.getElementById('modal-confirm');

  let selectedMember = null;
  let selectedStatus = null;
  let modalAction = null;
  let renewalPackages = [];
  let renewalPromotions = [];
  let searchRequestID = 0;
  let statusRequestID = 0;

  function formatDate(value) {
    if (!value) return '-';
    const isoDate = String(value).slice(0, 10);
    if (!/^\d{4}-\d{2}-\d{2}$/.test(isoDate)) return '-';
    return new Intl.DateTimeFormat('id-ID', {
      day: 'numeric',
      month: 'long',
      year: 'numeric',
      timeZone: 'UTC'
    }).format(new Date(isoDate + 'T00:00:00Z'));
  }

  function statusLabel(status, days) {
    if (status === 'aktif') return 'Aktif · sisa ' + days + ' hari';
    if (status === 'segera_berakhir') return 'Segera berakhir · sisa ' + days + ' hari';
    if (status === 'berakhir') {
      return days < 0 ? 'Berakhir (' + Math.abs(days) + ' hari lalu)' : 'Berakhir';
    }
    return 'Belum memiliki keanggotaan';
  }

  function statusClasses(status) {
    if (status === 'aktif') return 'bg-status-active-container text-on-status-active-container';
    if (status === 'segera_berakhir') return 'bg-status-warning-container text-on-status-warning-container';
    if (status === 'berakhir') return 'bg-status-expired-container text-on-status-expired-container';
    return 'bg-light-surface-container text-light-on-surface-variant';
  }

  async function requestJSON(path, options) {
    const response = await window.SIM_API.request(path, options);
    const data = await response.json();
    if (!response.ok) {
      const error = new Error(data.message || 'Permintaan gagal dengan status ' + response.status + '.');
      error.status = response.status;
      throw error;
    }
    return data;
  }

  function todayISO() {
    return window.SIM_ATURAN.formatTanggalISO(new Date());
  }

  function moneyToCents(value) {
    const match = String(value).match(/^(\d+)(?:\.(\d{1,2}))?$/);
    if (!match) throw new Error('Nominal dari server tidak valid.');
    return Number(match[1]) * 100 + Number((match[2] || '').padEnd(2, '0'));
  }

  function formatMoney(value) {
    return 'Rp' + (moneyToCents(value) / 100).toLocaleString('id-ID', {
      minimumFractionDigits: 0,
      maximumFractionDigits: 2
    });
  }

  function showToast(message, success) {
    toastText.textContent = message;
    toast.className = 'rounded-md px-gutter-lg py-gutter-md flex items-center justify-between gap-gutter-md border ' +
      (success
        ? 'bg-status-active-container text-on-status-active-container border-status-active/30'
        : 'bg-status-expired-container text-on-status-expired-container border-status-expired/30');
  }

  function clearSelection() {
    statusRequestID++;
    selectedMember = null;
    selectedStatus = null;
    resultCard.classList.add('hidden');
    visitButton.disabled = true;
    renewalButton.disabled = true;
    dailyButton.disabled = true;
    expiredHint.classList.add('hidden');
  }

  function renderStatus(member, status) {
    const membership = status.keanggotaan_terbaru;
    const state = status.status;
    const days = status.hari_tersisa == null ? 0 : status.hari_tersisa;

    memberName.textContent = member.nama;
    memberPhone.textContent = member.no_telepon;
    memberPackage.textContent = membership
      ? (member.keanggotaan_terbaru && member.keanggotaan_terbaru.nama_paket) || 'Paket #' + membership.id_paket
      : 'Belum ada paket';
    membershipStart.textContent = formatDate(membership && membership.tanggal_mulai);
    membershipEnd.textContent = formatDate(membership && membership.tanggal_berakhir);

    memberBadge.className = 'inline-flex items-center gap-gutter-xs px-gutter-md py-gutter-xs rounded-full ' + statusClasses(state);
    memberBadgeIcon.textContent = state === 'aktif'
      ? 'check_circle'
      : state === 'segera_berakhir'
        ? 'schedule'
        : state === 'berakhir'
          ? 'cancel'
          : 'info';
    memberBadgeText.textContent = statusLabel(state, days);

    selectedMember = member;
    selectedStatus = status;
    const canVisit = state === 'aktif' || state === 'segera_berakhir';
    visitButton.disabled = !canVisit;
    renewalButton.disabled = !membership;
    dailyButton.disabled = state !== 'berakhir' && state !== 'belum_terdaftar';

    if (state === 'berakhir') {
      expiredHint.textContent = 'Masa aktif sudah berakhir. Kunjungan aktif tidak dapat dicatat; pilih Perpanjang Paket atau Bayar Harian untuk melanjutkan.';
      expiredHint.classList.remove('hidden');
    } else if (state === 'belum_terdaftar') {
      expiredHint.textContent = 'Anggota ini belum memiliki keanggotaan. Pilih Bayar Harian untuk mencatat kunjungan tanpa paket member.';
      expiredHint.classList.remove('hidden');
    } else {
      expiredHint.classList.add('hidden');
    }

    resultCard.classList.remove('hidden');
  }

  function renderMatches(matches) {
    matchList.replaceChildren();
    matchCount.textContent = String(matches.length);
    matches.forEach(function (member) {
      const button = document.createElement('button');
      button.type = 'button';
      button.className = 'text-left p-gutter-md rounded-md border border-light-outline-variant hover:border-light-primary bg-light-surface-container-low flex items-center justify-between gap-gutter-md cursor-pointer';

      const identity = document.createElement('span');
      const name = document.createElement('span');
      name.className = 'block font-label text-label-lg';
      name.textContent = member.nama;
      const phone = document.createElement('span');
      phone.className = 'block font-mono text-mono-md text-light-on-surface-variant';
      phone.textContent = member.no_telepon;
      identity.append(name, phone);

      const badge = document.createElement('span');
      badge.className = 'shrink-0 px-gutter-sm py-gutter-xs rounded-full font-label text-label-md ' + statusClasses(member.status);
      badge.textContent = statusLabel(member.status, member.hari_tersisa == null ? 0 : member.hari_tersisa);
      button.append(identity, badge);
      button.addEventListener('click', function () {
        chooseMember(member);
      });
      matchList.appendChild(button);
    });
    matchBox.classList.remove('hidden');
  }

  async function chooseMember(member) {
    const requestID = ++statusRequestID;
    selectedMember = member;
    selectedStatus = null;
    resultCard.classList.remove('hidden');
    memberName.textContent = 'Memuat status anggota...';
    memberPhone.textContent = member.no_telepon;
    memberPackage.textContent = '-';
    membershipStart.textContent = '-';
    membershipEnd.textContent = '-';
    visitButton.disabled = true;
    renewalButton.disabled = true;
    dailyButton.disabled = true;
    expiredHint.classList.add('hidden');
    matchBox.classList.add('hidden');

    try {
      const status = await requestJSON('/anggota/' + encodeURIComponent(member.id_anggota) + '/status');
      if (requestID !== statusRequestID) return;
      renderStatus(member, status);
    } catch (error) {
      if (requestID !== statusRequestID || error.authHandled) return;
      clearSelection();
      showToast('Gagal mengambil status anggota: ' + error.message, false);
    }
  }

  searchForm.addEventListener('submit', async function (event) {
    event.preventDefault();
    const search = searchInput.value.trim();
    if (!search) {
      showToast('Masukkan nama atau nomor telepon anggota.', false);
      return;
    }

    const requestID = ++searchRequestID;
    clearSelection();
    matchBox.classList.add('hidden');
    const submitButton = searchForm.querySelector('button[type="submit"]');
    submitButton.disabled = true;
    try {
      const query = new URLSearchParams({ search: search });
      const matches = await requestJSON('/anggota?' + query.toString());
      if (requestID !== searchRequestID) return;
      if (!Array.isArray(matches)) {
        throw new Error('Backend mengembalikan format daftar anggota yang tidak valid.');
      }
      if (matches.length === 0) {
        showToast('Tidak ditemukan anggota dengan kata kunci "' + search + '".', false);
      } else if (matches.length === 1) {
        await chooseMember(matches[0]);
      } else {
        renderMatches(matches);
      }
    } catch (error) {
      if (requestID !== searchRequestID || error.authHandled) return;
      showToast('Pencarian anggota gagal: ' + error.message, false);
    } finally {
      if (requestID === searchRequestID) submitButton.disabled = false;
    }
  });

  visitButton.addEventListener('click', async function () {
    if (!selectedMember || !selectedStatus || visitButton.disabled) return;
    const member = selectedMember;
    const requestID = statusRequestID;
    visitButton.disabled = true;
    try {
      const result = await requestJSON(
        '/anggota/' + encodeURIComponent(member.id_anggota) + '/kunjungan',
        { method: 'POST' }
      );
      showToast(result.message || 'Kunjungan berhasil dicatat.', true);
    } catch (error) {
      if (error.authHandled) return;
      showToast(error.message || 'Gagal mencatat kunjungan.', false);
      if (error.status === 409 && selectedMember === member) {
        await chooseMember(member);
      }
    } finally {
      if (requestID === statusRequestID && selectedStatus) {
        visitButton.disabled = selectedStatus.status !== 'aktif' && selectedStatus.status !== 'segera_berakhir';
      }
    }
  });

  function updateRenewalSummary() {
    const membership = selectedStatus && selectedStatus.keanggotaan_terbaru;
    const selectedPackage = renewalPackages.find(function (item) {
      return String(item.id_paket) === renewalPackage.value;
    });
    const selectedPromotion = renewalPromotions.find(function (item) {
      return String(item.id_promosi) === renewalPromotion.value;
    });
    if (!membership || !selectedPackage) {
      renewalSummary.textContent = 'Pilih paket untuk melihat ringkasan perpanjangan.';
      return;
    }

    const baseCents = moneyToCents(selectedPackage.harga);
    const discountCents = selectedPromotion
      ? Math.min(baseCents, moneyToCents(selectedPromotion.potongan))
      : 0;
    const startDate = window.SIM_ATURAN.hitungTanggalMulaiPerpanjangan(
      String(membership.tanggal_berakhir).slice(0, 10),
      todayISO()
    );
    const endDate = window.SIM_ATURAN.hitungTanggalBerakhir(
      startDate,
      Number(selectedPackage.durasi_bulan)
    );
    renewalSummary.textContent =
      'Harga: ' + formatMoney(baseCents) +
      ' · Potongan: ' + formatMoney(discountCents) +
      ' · Total: ' + formatMoney(baseCents - discountCents) +
      '\nMasa aktif: ' + formatDate(startDate) + ' s/d ' + formatDate(endDate);
  }

  async function loadRenewalOptions() {
    modalConfirm.disabled = true;
    try {
      const results = await Promise.all([
        requestJSON('/paket'),
        requestJSON('/promosi'),
        requestJSON('/pengaturan')
      ]);
      renewalPackages = results[0];
      renewalPromotions = results[1];
      const settings = results[2];

      renewalPackage.replaceChildren();
      renewalPackages.forEach(function (item) {
        const option = document.createElement('option');
        option.value = item.id_paket;
        option.textContent = item.nama_paket + ' — ' + formatMoney(item.harga);
        renewalPackage.appendChild(option);
      });
      if (!renewalPackages.length) {
        const option = document.createElement('option');
        option.value = '';
        option.textContent = 'Belum ada paket aktif';
        renewalPackage.appendChild(option);
      } else {
        const currentMembership = selectedStatus && selectedStatus.keanggotaan_terbaru;
        const currentPackage = currentMembership && renewalPackages.find(function (item) {
          return Number(item.id_paket) === Number(currentMembership.id_paket);
        });
        renewalPackage.value = String(currentPackage ? currentPackage.id_paket : renewalPackages[0].id_paket);
      }

      renewalPromotion.replaceChildren();
      const noPromotion = document.createElement('option');
      noPromotion.value = '';
      noPromotion.textContent = 'Tanpa Promosi (Rp0)';
      renewalPromotion.appendChild(noPromotion);
      renewalPromotions.forEach(function (item) {
        const option = document.createElement('option');
        option.value = item.id_promosi;
        option.textContent = item.nama_promosi + ' (-' + formatMoney(item.potongan) + ')';
        renewalPromotion.appendChild(option);
      });

      const hasMethod = configurePaymentMethods(settings);

      renewalSummary.textContent = '';
      updateRenewalSummary();
      modalConfirm.disabled = !renewalPackages.length || !hasMethod;
      if (!renewalPackages.length) {
        modalDescription.textContent = 'Tidak ada paket aktif untuk dipilih.';
      } else if (!hasMethod) {
        modalDescription.textContent = 'Tidak ada metode pembayaran yang sedang aktif.';
      }
    } catch (error) {
      if (error.authHandled) return;
      modalAction = 'error';
      modalTitle.textContent = 'Gagal Memuat Perpanjangan';
      modalDescription.textContent = error.message || 'Data perpanjangan tidak dapat dimuat.';
      renewalFields.classList.add('hidden');
      modalMethodWrap.classList.add('hidden');
      modalConfirm.textContent = 'Mengerti';
      modalConfirm.disabled = false;
    }
  }

  function configurePaymentMethods(settings) {
    let firstActiveMethod = null;
    document.querySelectorAll('input[name="modal-metode"]').forEach(function (input) {
      const active = String(settings['metode_' + input.value]).toLowerCase() === 'aktif';
      input.disabled = !active;
      if (!active && input.checked) input.checked = false;
      input.closest('label').classList.toggle('hidden', !active);
      if (active && !firstActiveMethod) firstActiveMethod = input;
    });
    if (firstActiveMethod && !document.querySelector('input[name="modal-metode"]:checked')) {
      firstActiveMethod.checked = true;
    }
    return !!document.querySelector('input[name="modal-metode"]:checked:not(:disabled)');
  }

  async function loadDailyOptions() {
    modalConfirm.disabled = true;
    try {
      const settings = await requestJSON('/pengaturan');
      const dailyPrice = formatMoney(settings.harga_harian);
      const hasMethod = configurePaymentMethods(settings);
      dailyButtonLabel.textContent = 'Bayar Harian (' + dailyPrice + ')';
      modalDescription.textContent =
        'Catat kunjungan harian untuk ' + selectedMember.nama + ' dengan biaya ' + dailyPrice +
        '. Tidak membuat atau memperpanjang keanggotaan.';
      modalConfirm.disabled = !hasMethod;
      if (!hasMethod) modalDescription.textContent += ' Tidak ada metode pembayaran yang sedang aktif.';
    } catch (error) {
      if (error.authHandled) return;
      modalAction = 'error';
      modalTitle.textContent = 'Gagal Memuat Pembayaran Harian';
      modalDescription.textContent = error.message || 'Pengaturan pembayaran harian tidak dapat dimuat.';
      modalMethodWrap.classList.add('hidden');
      modalConfirm.textContent = 'Mengerti';
      modalConfirm.disabled = false;
    }
  }

  async function submitRenewal() {
    if (!selectedMember || !selectedStatus || !selectedStatus.keanggotaan_terbaru) return;
    const method = document.querySelector('input[name="modal-metode"]:checked:not(:disabled)');
    if (!method || !renewalPackage.value) return;

    modalConfirm.disabled = true;
    modalCancel.disabled = true;
    try {
      const result = await requestJSON(
        '/anggota/' + encodeURIComponent(selectedMember.id_anggota) + '/perpanjangan',
        {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            id_paket: Number(renewalPackage.value),
            id_promosi: renewalPromotion.value ? Number(renewalPromotion.value) : null,
            metode: method.value
          })
        }
      );

      const payment = result.pembayaran;
      const membership = result.keanggotaan;
      const packageInfo = renewalPackages.find(function (item) {
        return Number(item.id_paket) === Number(membership.id_paket);
      });
      selectedMember.keanggotaan_terbaru = {
        id_keanggotaan: membership.id_keanggotaan,
        id_paket: membership.id_paket,
        nama_paket: packageInfo ? packageInfo.nama_paket : 'Paket #' + membership.id_paket,
        tanggal_mulai: membership.tanggal_mulai,
        tanggal_berakhir: membership.tanggal_berakhir
      };
      const status = window.SIM_ATURAN.hitungStatusKeanggotaan(
        String(membership.tanggal_berakhir).slice(0, 10),
        todayISO()
      );
      selectedStatus = {
        id_anggota: selectedMember.id_anggota,
        status: status.kode,
        hari_tersisa: status.sisaHari,
        keanggotaan_terbaru: membership
      };
      renderStatus(selectedMember, selectedStatus);

      renewalReceiptText.textContent =
        'No. Pembayaran: ' + payment.id_pembayaran + '\n' +
        'Anggota: ' + payment.nama_anggota + '\n' +
        'Paket: ' + (packageInfo ? packageInfo.nama_paket : 'Paket #' + membership.id_paket) + '\n' +
        'Masa aktif: ' + formatDate(membership.tanggal_mulai) +
        ' s/d ' + formatDate(membership.tanggal_berakhir) + '\n' +
        'Metode: ' + payment.metode.toUpperCase() + '\n' +
        'Harga: ' + formatMoney(payment.harga_dasar) + '\n' +
        'Potongan: ' + formatMoney(payment.total_potongan) + '\n' +
        'Total: ' + formatMoney(payment.total_bayar);
      renewalFields.classList.add('hidden');
      modalMethodWrap.classList.add('hidden');
      renewalReceipt.classList.remove('hidden');
      modalAction = 'receipt';
      modalTitle.textContent = 'Perpanjangan Berhasil';
      modalDescription.textContent = 'Keanggotaan, pembayaran, pemasukan, dan kunjungan telah tersimpan.';
      modalCancel.textContent = 'Tutup';
      modalCancel.disabled = false;
      modalConfirm.textContent = 'Tutup';
      modalConfirm.disabled = false;
      showToast('Perpanjangan berhasil dicatat. ID pembayaran: ' + payment.id_pembayaran + '.', true);
    } catch (error) {
      if (error.authHandled) return;
      modalDescription.textContent = 'Perpanjangan gagal: ' + (error.message || 'permintaan tidak berhasil.');
      showToast('Perpanjangan gagal: ' + (error.message || 'permintaan tidak berhasil.'), false);
      modalCancel.disabled = false;
      modalConfirm.disabled = false;
    }
  }

  async function submitDailyPayment() {
    if (!selectedMember || !selectedStatus) return;
    const method = document.querySelector('input[name="modal-metode"]:checked:not(:disabled)');
    if (!method) return;

    modalConfirm.disabled = true;
    modalCancel.disabled = true;
    try {
      const result = await requestJSON(
        '/anggota/' + encodeURIComponent(selectedMember.id_anggota) + '/harian',
        {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ metode: method.value })
        }
      );
      const payment = result.pembayaran;
      renewalReceiptText.textContent =
        'No. Pembayaran: ' + payment.id_pembayaran + '\n' +
        'Anggota: ' + payment.nama_anggota + '\n' +
        'Jenis: Kunjungan harian (tanpa keanggotaan baru)\n' +
        'Metode: ' + payment.metode.toUpperCase() + '\n' +
        'Total: ' + formatMoney(payment.total_bayar);
      renewalFields.classList.add('hidden');
      modalMethodWrap.classList.add('hidden');
      renewalReceipt.classList.remove('hidden');
      modalAction = 'receipt';
      modalTitle.textContent = 'Pembayaran Harian Berhasil';
      modalDescription.textContent = 'Pembayaran dan kunjungan harian berhasil dicatat.';
      modalCancel.textContent = 'Tutup';
      modalCancel.disabled = false;
      modalConfirm.textContent = 'Tutup';
      modalConfirm.disabled = false;
      showToast('Pembayaran harian berhasil dicatat. ID pembayaran: ' + payment.id_pembayaran + '.', true);
    } catch (error) {
      if (error.authHandled) return;
      modalDescription.textContent = 'Pembayaran harian gagal: ' + (error.message || 'permintaan tidak berhasil.');
      showToast('Pembayaran harian gagal: ' + (error.message || 'permintaan tidak berhasil.'), false);
      modalCancel.disabled = false;
      modalConfirm.disabled = false;
    }
  }

  function showUpcomingFlow(action) {
    const isRenewal = action === 'perpanjangan';
    const isDaily = action === 'harian';
    modalAction = isRenewal ? 'perpanjangan' : 'harian';
    modalTitle.textContent = isRenewal ? 'Perpanjang Paket' : 'Bayar Harian';
    modalDescription.textContent = isRenewal
      ? 'Pilih paket, promosi, dan metode pembayaran untuk ' + selectedMember.nama + '.'
      : 'Memuat pengaturan pembayaran harian...';
    renewalFields.classList.toggle('hidden', !isRenewal);
    modalMethodWrap.classList.toggle('hidden', !isRenewal && !isDaily);
    renewalReceipt.classList.add('hidden');
    modalConfirm.textContent = isRenewal ? 'Simpan Perpanjangan' : 'Simpan Pembayaran Harian';
    modalConfirm.disabled = false;
    modalCancel.textContent = 'Batal';
    modalCancel.disabled = false;
    modal.classList.remove('hidden');
    if (isRenewal) loadRenewalOptions();
    if (isDaily) loadDailyOptions();
  }

  renewalPackage.addEventListener('change', updateRenewalSummary);
  renewalPromotion.addEventListener('change', updateRenewalSummary);
  renewalButton.addEventListener('click', function () {
    if (selectedMember && selectedStatus && !renewalButton.disabled) showUpcomingFlow('perpanjangan');
  });
  dailyButton.addEventListener('click', function () {
    if (selectedMember && selectedStatus && !dailyButton.disabled) showUpcomingFlow('harian');
  });
  modalCancel.addEventListener('click', function () {
    modal.classList.add('hidden');
  });
  modalConfirm.addEventListener('click', function () {
    if (modalAction === 'perpanjangan') {
      submitRenewal();
      return;
    }
    if (modalAction === 'harian') {
      submitDailyPayment();
      return;
    }
    modal.classList.add('hidden');
  });
  document.getElementById('toast-close').addEventListener('click', function () {
    toast.classList.add('hidden');
  });

  clearSelection();
})();
