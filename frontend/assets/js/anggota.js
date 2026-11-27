(function () {
  const tbody = document.getElementById('anggota-tbody');
  const searchInput = document.getElementById('filter-q');
  const statusFilter = document.getElementById('filter-status');
  const detailName = document.getElementById('det-nama');
  const detailPhone = document.getElementById('det-tel');
  const detailBadge = document.getElementById('det-badge');
  const detailRegistered = document.getElementById('det-daftar');
  const detailExpires = document.getElementById('det-akhir');
  const paymentHistory = document.getElementById('det-bayar');
  const visitHistory = document.getElementById('det-kunjungan');

  let members = [];
  let selectedID = null;
  let listRequestID = 0;
  let detailRequestID = 0;
  let searchTimer;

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

  function formatDateTime(value) {
    if (!value) return '-';
    const date = new Date(value);
    if (Number.isNaN(date.getTime())) return String(value);
    return new Intl.DateTimeFormat('id-ID', {
      dateStyle: 'medium',
      timeStyle: 'short'
    }).format(date);
  }

  function formatMoney(value) {
    const amount = Number(value);
    if (!Number.isFinite(amount)) return '-';
    return new Intl.NumberFormat('id-ID', {
      style: 'currency',
      currency: 'IDR',
      maximumFractionDigits: 0
    }).format(amount);
  }

  function statusLabel(status, days) {
    if (status === 'aktif') return days == null ? 'Aktif' : 'Aktif (' + days + ' hari)';
    if (status === 'segera_berakhir') return 'Segera berakhir (' + days + ' hari)';
    if (status === 'berakhir') return 'Berakhir';
    return 'Belum ada keanggotaan';
  }

  function statusClasses(status) {
    if (status === 'aktif') return 'bg-status-active-container text-on-status-active-container';
    if (status === 'segera_berakhir') return 'bg-status-warning-container text-on-status-warning-container';
    if (status === 'berakhir') return 'bg-status-expired-container text-on-status-expired-container';
    return 'bg-light-surface-container text-light-on-surface-variant';
  }

  function createBadge(status, days) {
    const badge = document.createElement('span');
    badge.className = 'inline-flex px-gutter-sm py-gutter-xs rounded-full font-label text-label-md ' + statusClasses(status);
    badge.textContent = statusLabel(status, days);
    return badge;
  }

  function showTableMessage(message) {
    const row = document.createElement('tr');
    const cell = document.createElement('td');
    cell.colSpan = 3;
    cell.className = 'px-gutter-md py-gutter-lg text-center text-light-on-surface-variant';
    cell.textContent = message;
    row.appendChild(cell);
    tbody.replaceChildren(row);
  }

  function showListItemMessage(list, message) {
    const item = document.createElement('li');
    item.textContent = message;
    list.replaceChildren(item);
  }

  function clearDetail(message) {
    detailName.textContent = message || 'Pilih anggota';
    detailPhone.textContent = '-';
    detailRegistered.textContent = '-';
    detailExpires.textContent = '-';
    detailBadge.textContent = '-';
    detailBadge.className = 'px-gutter-md py-gutter-xs rounded-full bg-light-surface-container text-light-on-surface-variant font-label text-label-md';
    showListItemMessage(paymentHistory, 'Belum ada riwayat pembayaran.');
    showListItemMessage(visitHistory, 'Belum ada catatan kunjungan/pelanggaran.');
  }

  async function requestJSON(path) {
    const response = await window.SIM_API.request(path);
    const data = await response.json();
    if (!response.ok) {
      throw new Error(data.message || 'Permintaan gagal dengan status ' + response.status + '.');
    }
    return data;
  }

  function renderMembers(nextMembers) {
    members = nextMembers;
    tbody.replaceChildren();

    if (members.length === 0) {
      selectedID = null;
      detailRequestID++;
      showTableMessage('Tidak ada anggota yang cocok dengan pencarian atau filter.');
      clearDetail('Tidak ada anggota');
      return;
    }

    members.forEach(function (member) {
      const memberID = String(member.id_anggota);
      const row = document.createElement('tr');
      row.className = 'hover:bg-light-surface-container-low cursor-pointer transition-colors';
      row.tabIndex = 0;
      row.dataset.memberId = memberID;
      row.setAttribute('aria-selected', memberID === selectedID ? 'true' : 'false');
      if (memberID === selectedID) row.classList.add('bg-light-surface-container-low');

      const nameCell = document.createElement('td');
      nameCell.className = 'px-gutter-md py-gutter-sm';
      const name = document.createElement('p');
      name.className = 'font-label text-label-lg text-light-on-surface';
      name.textContent = member.nama;
      const phone = document.createElement('p');
      phone.className = 'font-mono text-mono-md text-light-on-surface-variant';
      phone.textContent = member.no_telepon;
      nameCell.append(name, phone);

      const endCell = document.createElement('td');
      endCell.className = 'px-gutter-md py-gutter-sm font-body text-body-md text-light-on-surface-variant';
      endCell.textContent = formatDate(member.keanggotaan_terbaru && member.keanggotaan_terbaru.tanggal_berakhir);

      const statusCell = document.createElement('td');
      statusCell.className = 'px-gutter-md py-gutter-sm';
      statusCell.appendChild(createBadge(member.status, member.hari_tersisa));

      row.append(nameCell, endCell, statusCell);
      row.addEventListener('click', function () {
        selectMember(memberID);
      });
      row.addEventListener('keydown', function (event) {
        if (event.key === 'Enter' || event.key === ' ') {
          event.preventDefault();
          selectMember(memberID);
        }
      });
      tbody.appendChild(row);
    });

    if (!members.some(function (member) { return String(member.id_anggota) === selectedID; })) {
      selectedID = String(members[0].id_anggota);
      renderMembersSelection();
      loadMemberDetail(selectedID);
      return;
    }
    renderMembersSelection();
  }

  function renderMembersSelection() {
    tbody.querySelectorAll('tr[aria-selected]').forEach(function (row) {
      const selected = row.dataset.memberId === selectedID;
      row.setAttribute('aria-selected', selected ? 'true' : 'false');
      row.classList.toggle('bg-light-surface-container-low', selected);
    });
  }

  function selectMember(memberID) {
    selectedID = memberID;
    tbody.querySelectorAll('tr').forEach(function (row, index) {
      const selected = String(members[index] && members[index].id_anggota) === selectedID;
      row.setAttribute('aria-selected', selected ? 'true' : 'false');
      row.classList.toggle('bg-light-surface-container-low', selected);
    });
    loadMemberDetail(memberID);
  }

  async function loadMemberDetail(memberID) {
    const requestID = ++detailRequestID;
    clearDetail('Memuat detail anggota...');
    try {
      const detail = await requestJSON('/anggota/' + encodeURIComponent(memberID));
      if (requestID !== detailRequestID) return;
      renderDetail(detail);
    } catch (error) {
      if (requestID !== detailRequestID || error.authHandled) return;
      clearDetail('Gagal memuat detail anggota.');
      showListItemMessage(paymentHistory, error.message);
    }
  }

  function renderDetail(detail) {
    detailName.textContent = detail.nama;
    detailPhone.textContent = detail.no_telepon;
    detailRegistered.textContent = formatDate(detail.tanggal_daftar);
    detailExpires.textContent = formatDate(detail.keanggotaan_terbaru && detail.keanggotaan_terbaru.tanggal_berakhir);
    detailBadge.textContent = statusLabel(detail.status, detail.hari_tersisa);
    detailBadge.className = 'px-gutter-md py-gutter-xs rounded-full font-label text-label-md ' + statusClasses(detail.status);

    const payments = (detail.riwayat_pembayaran || []).map(function (payment) {
      const item = document.createElement('li');
      item.className = 'flex flex-wrap justify-between gap-gutter-xs';
      const label = document.createElement('span');
      label.textContent = (payment.jenis || 'Pembayaran') + ' (' + String(payment.metode || '-').toUpperCase() + ') · ' + formatDateTime(payment.waktu_bayar);
      const amount = document.createElement('span');
      amount.className = 'font-mono tabular-nums';
      amount.textContent = formatMoney(payment.total_bayar);
      item.append(label, amount);
      return item;
    });
    paymentHistory.replaceChildren(...payments);
    if (payments.length === 0) showListItemMessage(paymentHistory, 'Belum ada riwayat pembayaran.');

    const activities = [];
    (detail.riwayat_kunjungan || []).forEach(function (visit) {
      activities.push({
        date: visit.waktu_datang,
        label: 'Kunjungan: ' + formatDateTime(visit.waktu_datang) + ' (' + visit.status_saat_datang + ')',
        type: 'visit'
      });
    });
    (detail.riwayat_pelanggaran || []).forEach(function (violation) {
      activities.push({
        date: violation.tanggal,
        label: 'Pelanggaran: ' + formatDate(violation.tanggal) + (violation.catatan ? ' — ' + violation.catatan : ''),
        type: 'violation'
      });
    });
    activities.sort(function (a, b) {
      return new Date(b.date).getTime() - new Date(a.date).getTime();
    });
    const activityItems = activities.map(function (activity) {
      const item = document.createElement('li');
      item.textContent = activity.label;
      if (activity.type === 'violation') item.className = 'text-light-error';
      return item;
    });
    visitHistory.replaceChildren(...activityItems);
    if (activityItems.length === 0) showListItemMessage(visitHistory, 'Belum ada catatan kunjungan/pelanggaran.');
  }

  async function loadMembers() {
    const requestID = ++listRequestID;
    showTableMessage('Memuat daftar anggota...');
    const query = new URLSearchParams({
      search: searchInput.value.trim(),
      status: statusFilter.value
    });
    try {
      const data = await requestJSON('/anggota?' + query.toString());
      if (requestID !== listRequestID) return;
      renderMembers(data);
    } catch (error) {
      if (requestID !== listRequestID || error.authHandled) return;
      selectedID = null;
      detailRequestID++;
      showTableMessage('Gagal memuat daftar anggota: ' + error.message);
      clearDetail('Daftar anggota tidak tersedia.');
    }
  }

  searchInput.addEventListener('input', function () {
    window.clearTimeout(searchTimer);
    searchTimer = window.setTimeout(loadMembers, 250);
  });
  statusFilter.addEventListener('change', loadMembers);
  loadMembers();
})();
