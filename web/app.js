const app = {
    currentTab: 'dashboard',
    schedules: [],
    analysis: null,
    conflicts: [],
    deleteIdTarget: null,

    schedulePage: 1,
    schedulePerPage: 5,

    apiBase: '/api/schedules',
    apiProfile: '/api/profile',
    apiImportKSM: '/api/import/ksm',

    profile: null,
    ksmPreview: [],

    async init() {
    this.initTheme();
    this.injectThemeToggle();

    this.setupListeners();
    this.setupConfirm();

    this.switchTab('dashboard');

    await this.fetchProfile();
    await this.loadAllData();

    this.renderDashboard();
    },

    // =========================================================
// THEME / DARK MODE
// =========================================================

initTheme() {
    const savedTheme = localStorage.getItem('kelaskuy-theme');

    if (savedTheme === 'dark' || savedTheme === 'light') {
        this.theme = savedTheme;
    } else {
        const prefersDark = window.matchMedia &&
            window.matchMedia('(prefers-color-scheme: dark)').matches;

        this.theme = prefersDark ? 'dark' : 'light';
    }

    this.applyTheme(this.theme);
},

injectThemeToggle() {
    if (document.getElementById('theme-toggle-btn')) {
        this.updateThemeToggle();
        return;
    }

    const wrapper = document.createElement('div');
    wrapper.className = 'theme-toggle-wrapper';

    wrapper.innerHTML = `
        <button id="theme-toggle-btn" class="theme-toggle-btn" type="button" onclick="app.toggleTheme()">
            <i class="ph ph-moon"></i>
            <span>Dark</span>
        </button>
    `;

    document.body.appendChild(wrapper);
    this.updateThemeToggle();
},

applyTheme(theme) {
    this.theme = theme === 'dark' ? 'dark' : 'light';

    document.documentElement.setAttribute('data-theme', this.theme);
    localStorage.setItem('kelaskuy-theme', this.theme);

    this.updateThemeToggle();
},

toggleTheme() {
    const nextTheme = this.theme === 'dark' ? 'light' : 'dark';
    this.applyTheme(nextTheme);
},

updateThemeToggle() {
    const btn = document.getElementById('theme-toggle-btn');

    if (!btn) return;

    if (this.theme === 'dark') {
        btn.innerHTML = `
            <i class="ph ph-sun"></i>
            <span>Light</span>
        `;
        btn.setAttribute('aria-label', 'Aktifkan light mode');
    } else {
        btn.innerHTML = `
            <i class="ph ph-moon"></i>
            <span>Dark</span>
        `;
        btn.setAttribute('aria-label', 'Aktifkan dark mode');
    }
},

    // =========================================================
    // PROFILE
    // =========================================================

    async fetchProfile() {
        try {
            const res = await fetch(this.apiProfile);
            const json = await res.json();

            this.profile = json.data || null;
        } catch (e) {
            console.warn("Backend profile tidak merespon.");

            if (this.profile === undefined) {
                this.profile = null;
            }
        }

        this.renderProfileHeader();
    },

    getInitials(name) {
        if (!name || typeof name !== 'string') return "M";

        const parts = name.trim().split(" ").filter(Boolean);

        if (parts.length === 0) return "M";
        if (parts.length === 1) return parts[0].charAt(0).toUpperCase();

        return (parts[0].charAt(0) + parts[parts.length - 1].charAt(0)).toUpperCase();
    },

    getFirstName(name) {
        if (!name || typeof name !== 'string') return "Mahasiswa";
        return name.trim().split(" ")[0] || "Mahasiswa";
    },

    renderProfileHeader() {
    const greeting = document.getElementById('profile-greeting');
    const subtitle = document.getElementById('profile-subtitle');
    const avatarBox = document.getElementById('profile-avatar-container');
    const btnText = document.getElementById('btn-edit-text');
    const profileBox = document.getElementById('profile-box');

    if (!greeting || !subtitle || !avatarBox || !btnText) return;

    if (profileBox) {
        profileBox.className = "profile-hero-card p-5 md:p-6 flex items-center justify-between gap-4 relative overflow-hidden";
    }

    if (this.profile) {
        const fullName = this.profile.full_name || "Mahasiswa";

        greeting.innerHTML = `Halo, ${this.getFirstName(fullName)}! 👋`;
        subtitle.innerHTML = `Berikut jadwal kuliah dan reminder kamu hari ini.`;
        btnText.innerHTML = "Edit Profile";

        if (this.profile.profile_photo) {
            avatarBox.innerHTML = `
                <img src="${this.profile.profile_photo}" 
                     class="profile-avatar-img" 
                     alt="Profile">
            `;
        } else {
            avatarBox.innerHTML = `
                <div class="profile-avatar-fallback">
                    ${this.getInitials(fullName)}
                </div>
            `;
        }
    } else {
        greeting.innerHTML = `Halo, Mahasiswa! 👋`;
        subtitle.innerHTML = `Lengkapi profile kamu agar dashboard lebih personal.`;
        btnText.innerHTML = "Lengkapi Profile";

        avatarBox.innerHTML = `
            <div class="profile-avatar-fallback">
                <i class="ph ph-user"></i>
            </div>
        `;
    }
},

    openProfileModal() {
        const modal = document.getElementById('profile-modal');
        const content = document.getElementById('profile-content');
        const preview = document.getElementById('modal-avatar-preview');
        const btnDel = document.getElementById('btn-del-photo');
        const form = document.getElementById('profile-form');

        if (!modal || !content || !preview || !btnDel || !form) return;

        content.classList.add('modal-card');

        if (this.profile) {
            document.getElementById('prof-name').value = this.profile.full_name || "";
            document.getElementById('prof-nim').value = this.profile.nim || "";
            document.getElementById('prof-class').value = this.profile.class_name || "";
            document.getElementById('prof-major').value = this.profile.major || "";
            document.getElementById('prof-year').value = this.profile.enrollment_year || "";

            if (this.profile.profile_photo) {
                preview.innerHTML = `
                    <img src="${this.profile.profile_photo}" class="w-full h-full object-cover" alt="Profile">
                `;
                btnDel.classList.remove('hidden');
            } else {
                preview.innerHTML = this.getInitials(this.profile.full_name);
                btnDel.classList.add('hidden');
            }
        } else {
            form.reset();
            preview.innerHTML = `<i class="ph ph-user"></i>`;
            btnDel.classList.add('hidden');
        }

        modal.classList.remove('hidden');

        setTimeout(() => {
            modal.classList.remove('opacity-0');
            content.classList.remove('scale-95');
        }, 10);
    },

    closeProfileModal() {
        const modal = document.getElementById('profile-modal');
        const content = document.getElementById('profile-content');

        if (!modal || !content) return;

        modal.classList.add('opacity-0');
        content.classList.add('scale-95');

        setTimeout(() => {
            modal.classList.add('hidden');
        }, 300);
    },

    async saveProfile(e) {
        e.preventDefault();

        const btn = document.getElementById('prof-submit-btn');

        const body = {
            full_name: document.getElementById('prof-name').value.trim(),
            nim: document.getElementById('prof-nim').value.trim(),
            class_name: document.getElementById('prof-class').value.trim(),
            major: document.getElementById('prof-major').value.trim(),
            enrollment_year: parseInt(document.getElementById('prof-year').value, 10)
        };

        if (!body.full_name || !body.nim || !body.class_name || !body.major || !body.enrollment_year) {
            this.showToast('Semua field profile wajib diisi.', 'error');
            return;
        }

        if (body.enrollment_year < 2000 || body.enrollment_year > 2100) {
            this.showToast('Tahun angkatan tidak valid.', 'error');
            return;
        }

        if (btn) {
            btn.innerHTML = `<i class="ph ph-spinner animate-spin"></i> Menyimpan...`;
            btn.disabled = true;
        }

        try {
            const res = await fetch(this.apiProfile, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(body)
            });

            const json = await res.json();

            if (!res.ok || !json.success) {
                throw new Error(json.message || 'Gagal menyimpan profile.');
            }

            this.showToast('Profile berhasil disimpan.', 'success');
        } catch (err) {
            this.showToast(err.message || 'Gagal menyimpan profile.', 'error');
        } finally {
            if (btn) {
                btn.innerHTML = `Simpan Profile`;
                btn.disabled = false;
            }

            this.closeProfileModal();
            await this.fetchProfile();
        }
    },

    async uploadProfilePhoto(e) {
        const file = e.target.files[0];

        if (!file) return;

        if (file.size > 2 * 1024 * 1024) {
            this.showToast('Ukuran file maksimal 2MB.', 'error');
            e.target.value = "";
            return;
        }

        const allowedTypes = ['image/jpeg', 'image/png', 'image/webp'];

        if (!allowedTypes.includes(file.type)) {
            this.showToast('Format foto harus JPG, PNG, atau WEBP.', 'error');
            e.target.value = "";
            return;
        }

        const formData = new FormData();
        formData.append('photo', file);

        try {
            const res = await fetch(`${this.apiProfile}/upload-photo`, {
                method: 'POST',
                body: formData
            });

            const json = await res.json();

            if (!res.ok || !json.success) {
                throw new Error(json.message || 'Gagal upload foto.');
            }

            this.showToast('Foto berhasil diupload.', 'success');

            await this.fetchProfile();
            this.openProfileModal();
        } catch (err) {
            this.showToast(err.message || 'Gagal upload foto.', 'error');
        } finally {
            e.target.value = "";
        }
    },

    async deleteProfilePhoto() {
        try {
            const res = await fetch(`${this.apiProfile}/photo`, {
                method: 'DELETE'
            });

            const json = await res.json();

            if (!res.ok || !json.success) {
                throw new Error(json.message || 'Gagal hapus foto.');
            }

            this.showToast('Foto berhasil dihapus.', 'success');

            await this.fetchProfile();
            this.openProfileModal();
        } catch (err) {
            this.showToast(err.message || 'Gagal hapus foto.', 'error');
        }
    },

    // =========================================================
    // IMPORT KSM
    // =========================================================

    openImportKSMModal() {
        const modal = document.getElementById('import-ksm-modal');
        const content = document.getElementById('import-ksm-content');
        const form = document.getElementById('import-ksm-form');
        const previewContainer = document.getElementById('import-ksm-preview-container');
        const status = document.getElementById('import-ksm-status');

        if (!modal || !content || !form || !previewContainer || !status) return;

        content.classList.add('modal-card');

        form.reset();
        this.ksmPreview = [];

        previewContainer.classList.add('hidden');
        status.innerHTML = 'Format yang didukung: PDF teks, maksimal 10MB.';

        modal.classList.remove('hidden');

        setTimeout(() => {
            modal.classList.remove('opacity-0');
            content.classList.remove('scale-95');
        }, 10);
    },

    closeImportKSMModal() {
        const modal = document.getElementById('import-ksm-modal');
        const content = document.getElementById('import-ksm-content');

        if (!modal || !content) return;

        modal.classList.add('opacity-0');
        content.classList.add('scale-95');

        setTimeout(() => {
            modal.classList.add('hidden');
        }, 300);
    },

    async previewImportKSM(e) {
        e.preventDefault();

        const fileInput = document.getElementById('import-ksm-file');
        const btn = document.getElementById('import-ksm-preview-btn');
        const status = document.getElementById('import-ksm-status');

        if (!fileInput || !fileInput.files || fileInput.files.length === 0) {
            this.showToast('Pilih file KSM PDF dulu.', 'error');
            return;
        }

        const file = fileInput.files[0];

        if (file.type !== 'application/pdf') {
            this.showToast('File harus berformat PDF.', 'error');
            return;
        }

        if (file.size > 10 * 1024 * 1024) {
            this.showToast('Ukuran PDF maksimal 10MB.', 'error');
            return;
        }

        const formData = new FormData();
        formData.append('file', file);

        if (btn) {
            btn.innerHTML = `<i class="ph ph-spinner animate-spin"></i> Menganalisis...`;
            btn.disabled = true;
        }

        if (status) {
            status.innerHTML = 'Sedang membaca dan menganalisis isi KSM...';
        }

        try {
            const res = await fetch(`${this.apiImportKSM}/preview`, {
                method: 'POST',
                body: formData
            });

            const json = await res.json();

            if (!res.ok || !json.success) {
                throw new Error(json.message || 'Gagal menganalisis KSM.');
            }

            this.ksmPreview = Array.isArray(json.data) ? json.data : [];

            if (this.ksmPreview.length === 0) {
                throw new Error('Tidak ada jadwal yang terbaca dari KSM.');
            }

            this.renderKSMPreview();

            if (status) {
                status.innerHTML = `${this.ksmPreview.length} jadwal berhasil dibaca dari KSM.`;
            }

            this.showToast('KSM berhasil dianalisis.', 'success');
        } catch (err) {
            this.ksmPreview = [];
            this.renderKSMPreview();

            if (status) {
                status.innerHTML = err.message || 'Gagal menganalisis KSM.';
            }

            this.showToast(err.message || 'Gagal menganalisis KSM.', 'error');
        } finally {
            if (btn) {
                btn.innerHTML = `<i class="ph ph-magnifying-glass"></i> Analisis PDF`;
                btn.disabled = false;
            }
        }
    },

    renderKSMPreview() {
        const previewContainer = document.getElementById('import-ksm-preview-container');
        const table = document.getElementById('import-ksm-table');

        if (!previewContainer || !table) return;

        if (!this.ksmPreview || this.ksmPreview.length === 0) {
            previewContainer.classList.add('hidden');
            table.innerHTML = '';
            return;
        }

        previewContainer.classList.remove('hidden');

        table.innerHTML = this.ksmPreview.map(item => `
            <tr>
                <td class="p-4 font-medium">${item.course_name || '-'}</td>
                <td class="p-4 text-sm text-slate-500">${item.lecturer || '-'}</td>
                <td class="p-4">
                    <span class="text-[10px] font-bold px-2 py-0.5 rounded-full badge-${(item.day || '').toLowerCase()}">
                        ${item.day || '-'}
                    </span>
                </td>
                <td class="p-4 text-sm">${item.start_time || '-'} - ${item.end_time || '-'}</td>
                <td class="p-4 text-sm">${item.room || '-'}</td>
                <td class="p-4 text-sm">${item.credit || 0}</td>
            </tr>
        `).join('');
    },

    async saveImportedKSM() {
        const btn = document.getElementById('import-ksm-save-btn');

        if (!this.ksmPreview || this.ksmPreview.length === 0) {
            this.showToast('Tidak ada data KSM untuk disimpan.', 'error');
            return;
        }

        if (btn) {
            btn.innerHTML = `<i class="ph ph-spinner animate-spin"></i> Menyimpan...`;
            btn.disabled = true;
        }

        try {
            const res = await fetch(`${this.apiImportKSM}/save`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json'
                },
                body: JSON.stringify({
                    schedules: this.ksmPreview
                })
            });

            const json = await res.json();

            if (!res.ok || !json.success) {
                throw new Error(json.message || 'Gagal menyimpan jadwal dari KSM.');
            }

            this.showToast('Jadwal dari KSM berhasil disimpan.', 'success');

            this.closeImportKSMModal();

            await this.loadAllData();
            this.schedulePage = 1;
            this.switchTab('schedules');
        } catch (err) {
            this.showToast(err.message || 'Gagal menyimpan jadwal dari KSM.', 'error');
        } finally {
            if (btn) {
                btn.innerHTML = `<i class="ph ph-floppy-disk"></i> Simpan ke Jadwal`;
                btn.disabled = false;
            }
        }
    },

    // =========================================================
    // VIEW ROUTING
    // =========================================================

    switchTab(tabName) {
        this.currentTab = tabName;

        document.querySelectorAll('.nav-btn').forEach(btn => {
            btn.classList.toggle('active', btn.dataset.tab === tabName);
        });

        document.querySelectorAll('.view-section').forEach(sec => {
            sec.classList.add('hidden');
        });

        const targetView = document.getElementById(`view-${tabName}`);

        if (targetView) {
            targetView.classList.remove('hidden');
        }

        if (tabName === 'dashboard') this.renderDashboard();
        if (tabName === 'schedules') this.renderSchedules();
        if (tabName === 'conflicts') this.renderConflicts();

        const fab = document.getElementById('mobile-fab');

        if (fab) {
            if (tabName === 'schedules') {
                fab.classList.remove('hidden');
            } else {
                fab.classList.add('hidden');
            }
        }

        const mainScroll = document.getElementById('main-scroll');

        if (mainScroll) {
            mainScroll.scrollTo(0, 0);
        }
    },

    setupListeners() {
        const searchInput = document.getElementById('search-input');
        const filterDay = document.getElementById('filter-day');
        const sortSelect = document.getElementById('sort-select');

        const resetPageAndRender = () => {
            this.schedulePage = 1;
            this.renderSchedules();
        };

        if (searchInput) {
            searchInput.addEventListener('input', resetPageAndRender);
        }

        if (filterDay) {
            filterDay.addEventListener('change', resetPageAndRender);
        }

        if (sortSelect) {
            sortSelect.addEventListener('change', resetPageAndRender);
        }
    },

    // =========================================================
    // API
    // =========================================================

    async fetchWithFallback(url, options = {}) {
        try {
            const res = await fetch(url, options);
            const json = await res.json();

            if (!res.ok || json.success === false) {
                throw new Error(json.message || 'Server error');
            }

            return json.data;
        } catch (error) {
            console.warn("Backend tidak merespon. Menggunakan dummy data fallback.");
            return this.getDummyData(url);
        }
    },

    async loadAllData() {
    this.showSkeletonDashboard();
    this.showSkeletonSchedules();

    try {
        const [scheds, anal, confs] = await Promise.all([
            this.fetchWithFallback(this.apiBase),
            this.fetchWithFallback(`${this.apiBase}/analysis`),
            this.fetchWithFallback(`${this.apiBase}/conflicts`)
        ]);

        this.schedules = Array.isArray(scheds) ? scheds : [];
        this.analysis = anal || {};
        this.conflicts = Array.isArray(confs) ? confs : [];
    } catch (e) {
        console.error("Gagal memuat data:", e);

        this.schedules = [];
        this.analysis = {};
        this.conflicts = [];

        this.showToast('Gagal memuat data.', 'error');
    } finally {
        if (this.currentTab === 'dashboard') {
            this.renderDashboard();
        }

        if (this.currentTab === 'schedules') {
            this.renderSchedules();
        }

        if (this.currentTab === 'conflicts') {
            this.renderConflicts();
        }
    }
},

    // =========================================================
// DASHBOARD
// =========================================================

renderDashboard() {
    const cMetrics = document.getElementById('dash-metrics');
    let cExtremes = document.getElementById('dash-extremes');

    if (!cMetrics) {
        console.warn("Elemen dash-metrics belum tersedia di HTML.");
        return;
    }

    if (!cExtremes) {
        cExtremes = document.createElement('div');
        cExtremes.id = 'dash-extremes';
        cExtremes.className = 'grid grid-cols-1 md:grid-cols-2 gap-4';

        cMetrics.insertAdjacentElement('afterend', cExtremes);
    }

    const d = this.analysis || {};

    const totalSchedules = d.total_schedules ?? this.schedules.length ?? 0;
    const totalCredits = d.total_credits ?? this.schedules.reduce((sum, item) => sum + (Number(item.credit) || 0), 0);
    const totalDuration = d.total_duration_minutes ?? this.calculateTotalDurationFromSchedules();
    const totalConflicts = Array.isArray(this.conflicts) ? this.conflicts.length : 0;

    cMetrics.innerHTML = `
        ${this.statCard('Total MK', totalSchedules, 'ph-books', 'primary')}
        ${this.statCard('Total SKS', totalCredits, 'ph-star', 'secondary')}
        ${this.statCard('Total Menit', totalDuration, 'ph-clock', 'accent')}
        ${this.statCard('Bentrok', totalConflicts, 'ph-warning-octagon', 'danger')}
        ${this.statCard('Hari Padat', d.busiest_day || '-', 'ph-trend-up', 'warning')}
        ${this.statCard('Hari Kosong', d.emptiest_day || '-', 'ph-trend-down', 'success')}
    `;

    const longest = d.longest_course
        ? `${d.longest_course.course_name || '-'} (${d.longest_course.start_time || '-'}-${d.longest_course.end_time || '-'})`
        : '-';

    const shortest = d.shortest_course
        ? `${d.shortest_course.course_name || '-'} (${d.shortest_course.start_time || '-'}-${d.shortest_course.end_time || '-'})`
        : '-';

    cExtremes.innerHTML = `
        <div class="glass-card p-5 relative overflow-hidden">
            <div class="absolute -right-4 -bottom-4 opacity-10">
                <i class="ph ph-hourglass-high text-8xl text-indigo-600"></i>
            </div>

            <p class="text-sm text-slate-500 mb-1">Durasi Terlama</p>
            <p class="text-lg font-bold truncate text-slate-900">${longest}</p>
        </div>

        <div class="glass-card p-5 relative overflow-hidden">
            <div class="absolute -right-4 -bottom-4 opacity-10">
                <i class="ph ph-hourglass-low text-8xl text-rose-500"></i>
            </div>

            <p class="text-sm text-slate-500 mb-1">Durasi Tersingkat</p>
            <p class="text-lg font-bold truncate text-slate-900">${shortest}</p>
        </div>
    `;

    this.renderTodayScheduleDashboard();
},

statCard(label, value, icon, color) {
    const colors = {
        primary: {
            bg: 'bg-indigo-500/10',
            text: 'text-indigo-600'
        },
        secondary: {
            bg: 'bg-violet-500/10',
            text: 'text-violet-600'
        },
        accent: {
            bg: 'bg-rose-500/10',
            text: 'text-rose-500'
        },
        danger: {
            bg: 'bg-red-500/10',
            text: 'text-red-500'
        },
        warning: {
            bg: 'bg-amber-500/10',
            text: 'text-amber-500'
        },
        success: {
            bg: 'bg-emerald-500/10',
            text: 'text-emerald-500'
        }
    };

    const selected = colors[color] || colors.primary;

    return `
        <div class="glass-card p-4 flex flex-col items-start justify-center relative overflow-hidden glass-card-hover min-h-[112px]">
            <div class="p-2 ${selected.bg} rounded-xl mb-3">
                <i class="ph ${icon} text-xl ${selected.text}"></i>
            </div>

            <h3 class="text-2xl font-bold mb-1 text-slate-900">${value}</h3>
            <p class="text-xs text-slate-500">${label}</p>
        </div>
    `;
},

calculateTotalDurationFromSchedules() {
    if (!Array.isArray(this.schedules)) return 0;

    return this.schedules.reduce((total, item) => {
        const start = this.timeToMinutes(item.start_time);
        const end = this.timeToMinutes(item.end_time);

        if (end <= start) return total;

        return total + (end - start);
    }, 0);
},

// =========================================================
// TODAY DASHBOARD - WIB BASED
// =========================================================

getWIBDateInfo() {
    const now = new Date();

    const formatter = new Intl.DateTimeFormat('id-ID', {
        timeZone: 'Asia/Jakarta',
        weekday: 'long',
        hour: '2-digit',
        minute: '2-digit',
        hour12: false,
        hourCycle: 'h23'
    });

    const parts = formatter.formatToParts(now);

    const weekday = parts.find(part => part.type === 'weekday')?.value || '';
    const hour = parts.find(part => part.type === 'hour')?.value || '00';
    const minute = parts.find(part => part.type === 'minute')?.value || '00';

    const safeHour = Number(hour) || 0;
    const safeMinute = Number(minute) || 0;

    return {
        day: this.normalizeDayName(weekday),
        hour: safeHour,
        minute: safeMinute,
        currentMinutes: safeHour * 60 + safeMinute,
        timeText: `${String(safeHour).padStart(2, '0')}:${String(safeMinute).padStart(2, '0')} WIB`
    };
},

normalizeDayName(day) {
    const value = String(day || '').toLowerCase().trim();

    const map = {
        'senin': 'Senin',
        'selasa': 'Selasa',
        'rabu': 'Rabu',
        'kamis': 'Kamis',
        'jumat': 'Jumat',
        'jum’at': 'Jumat',
        'jumat': 'Jumat',
        'sabtu': 'Sabtu',
        'minggu': 'Minggu'
    };

    return map[value] || String(day || '');
},

timeToMinutes(time) {
    if (!time || typeof time !== 'string') return 0;

    const parts = time.split(':');

    const hour = Number(parts[0]) || 0;
    const minute = Number(parts[1]) || 0;

    return hour * 60 + minute;
},

getTodayScheduleGroups() {
    const wib = this.getWIBDateInfo();

    const todaySchedules = (Array.isArray(this.schedules) ? this.schedules : [])
        .filter(item => item.day === wib.day)
        .map(item => {
            const startMinutes = this.timeToMinutes(item.start_time);
            const endMinutes = this.timeToMinutes(item.end_time);

            let status = 'upcoming';

            if (wib.currentMinutes >= endMinutes) {
                status = 'done';
            } else if (wib.currentMinutes >= startMinutes && wib.currentMinutes < endMinutes) {
                status = 'ongoing';
            }

            return {
                ...item,
                startMinutes,
                endMinutes,
                status
            };
        })
        .sort((a, b) => a.startMinutes - b.startMinutes);

    return {
        wib,
        todaySchedules,
        upcoming: todaySchedules.filter(item => item.status === 'upcoming'),
        ongoing: todaySchedules.filter(item => item.status === 'ongoing'),
        done: todaySchedules.filter(item => item.status === 'done')
    };
},

renderTodayScheduleDashboard() {
    let container = document.getElementById('today-schedule-section');

    if (!container) {
        const extremes = document.getElementById('dash-extremes');

        if (!extremes || !extremes.parentElement) return;

        container = document.createElement('div');
        container.id = 'today-schedule-section';
        container.className = 'grid grid-cols-1 xl:grid-cols-3 gap-4';

        extremes.insertAdjacentElement('afterend', container);
    }

    const groups = this.getTodayScheduleGroups();

    container.innerHTML = `
        ${this.todaySchedulePanel({
            title: 'Kuliah Hari Ini',
            subtitle: `${groups.wib.day}, ${groups.wib.timeText}`,
            icon: 'ph-calendar-dots',
            color: 'indigo',
            items: groups.todaySchedules,
            emptyText: `Tidak ada jadwal kuliah hari ${groups.wib.day}.`
        })}

        ${this.todaySchedulePanel({
            title: 'Yang Akan Datang',
            subtitle: 'Belum dimulai hari ini',
            icon: 'ph-clock-countdown',
            color: 'rose',
            items: groups.upcoming,
            emptyText: 'Tidak ada jadwal yang akan datang hari ini.'
        })}

        ${this.todaySchedulePanel({
            title: 'Sudah Selesai',
            subtitle: 'Kelas yang sudah lewat',
            icon: 'ph-check-circle',
            color: 'emerald',
            items: groups.done,
            emptyText: 'Belum ada kelas yang selesai hari ini.'
        })}
    `;
},

todaySchedulePanel({ title, subtitle, icon, color, items, emptyText }) {
    const colorMap = {
        indigo: {
            bg: 'bg-indigo-500/10',
            text: 'text-indigo-600'
        },
        rose: {
            bg: 'bg-rose-500/10',
            text: 'text-rose-500'
        },
        emerald: {
            bg: 'bg-emerald-500/10',
            text: 'text-emerald-500'
        }
    };

    const selected = colorMap[color] || colorMap.indigo;
    const safeItems = Array.isArray(items) ? items : [];

    const content = safeItems.length > 0
        ? safeItems.map(item => this.todayScheduleItem(item)).join('')
        : `
            <div class="rounded-2xl border border-slate-100 bg-slate-50/70 p-4 text-center">
                <i class="ph ph-coffee text-3xl text-slate-300"></i>
                <p class="text-sm text-slate-500 mt-2">${emptyText}</p>
            </div>
        `;

    return `
        <div class="glass-card p-5 flex flex-col gap-4">
            <div class="flex items-start justify-between gap-3">
                <div>
                    <div class="flex items-center gap-2 mb-1">
                        <div class="w-9 h-9 rounded-xl ${selected.bg} flex items-center justify-center">
                            <i class="ph ${icon} ${selected.text} text-xl"></i>
                        </div>
                        <h3 class="font-bold text-slate-900">${title}</h3>
                    </div>
                    <p class="text-xs text-slate-500">${subtitle}</p>
                </div>

                <div class="text-xs font-bold ${selected.text} ${selected.bg} px-2.5 py-1 rounded-full">
                    ${safeItems.length}
                </div>
            </div>

            <div class="flex flex-col gap-3 max-h-[330px] overflow-y-auto pr-1">
                ${content}
            </div>
        </div>
    `;
},

todayScheduleItem(item) {
    return `
        <div class="rounded-2xl border border-slate-100 bg-white/80 p-4 hover:border-indigo-200 transition-all">
            <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                    <h4 class="font-bold text-sm text-slate-900 leading-tight">
                        ${item.course_name || '-'}
                    </h4>

                    <div class="flex flex-wrap items-center gap-2 mt-2 text-xs text-slate-500">
                        <span class="inline-flex items-center gap-1">
                            <i class="ph ph-clock text-indigo-500"></i>
                            ${item.start_time || '-'} - ${item.end_time || '-'}
                        </span>

                        <span class="inline-flex items-center gap-1">
                            <i class="ph ph-map-pin text-rose-400"></i>
                            ${item.room || '-'}
                        </span>
                    </div>

                    <p class="text-xs text-slate-400 mt-1">
                        ${item.lecturer || '-'} • ${item.credit || 0} SKS
                    </p>
                </div>

                ${this.todayStatusBadge(item.status)}
            </div>
        </div>
    `;
},

todayStatusBadge(status) {
    if (status === 'ongoing') {
        return `
            <span class="shrink-0 text-[10px] font-bold px-2 py-1 rounded-full bg-amber-500/10 text-amber-600 border border-amber-200">
                Berlangsung
            </span>
        `;
    }

    if (status === 'done') {
        return `
            <span class="shrink-0 text-[10px] font-bold px-2 py-1 rounded-full bg-emerald-500/10 text-emerald-600 border border-emerald-200">
                Selesai
            </span>
        `;
    }

    return `
        <span class="shrink-0 text-[10px] font-bold px-2 py-1 rounded-full bg-rose-500/10 text-rose-500 border border-rose-200">
            Nanti
        </span>
    `;
},
    

    // =========================================================
    // SCHEDULES
    // =========================================================

    renderSchedules() {
        const container = document.getElementById('schedule-list-container');

        if (!container) return;

        let data = [...this.schedules];

        const searchInput = document.getElementById('search-input');
        const filterDay = document.getElementById('filter-day');
        const sortSelect = document.getElementById('sort-select');

        const keyword = searchInput ? searchInput.value.toLowerCase().trim() : "";
        const day = filterDay ? filterDay.value : "";
        const sort = sortSelect ? sortSelect.value : "default";

        if (keyword) {
            data = data.filter(s =>
                (s.course_name || "").toLowerCase().includes(keyword) ||
                (s.lecturer || "").toLowerCase().includes(keyword) ||
                (s.room || "").toLowerCase().includes(keyword)
            );
        }

        if (day) {
            data = data.filter(s => s.day === day);
        }

        if (sort === 'day_time') {
            const order = {
                "Senin": 1,
                "Selasa": 2,
                "Rabu": 3,
                "Kamis": 4,
                "Jumat": 5,
                "Sabtu": 6,
                "Minggu": 7
            };

            data.sort((a, b) => {
                const dayA = order[a.day] || 99;
                const dayB = order[b.day] || 99;

                if (dayA !== dayB) return dayA - dayB;

                return (a.start_time || "").localeCompare(b.start_time || "");
            });
        }

        if (data.length === 0) {
            container.innerHTML = `
                <div class="glass-card p-10 flex flex-col items-center text-center">
                    <div class="empty-state-icon w-16 h-16 rounded-2xl flex items-center justify-center mb-4">
                        <i class="ph ph-folder-open text-3xl"></i>
                    </div>
                    <h3 class="text-lg font-bold text-slate-800">Tidak ada jadwal</h3>
                    <p class="text-sm text-slate-500">Data jadwal kosong atau tidak ditemukan.</p>
                </div>
            `;
            return;
        }

        const totalItems = data.length;
        const totalPages = Math.ceil(totalItems / this.schedulePerPage);

        if (this.schedulePage > totalPages) {
            this.schedulePage = totalPages;
        }

        if (this.schedulePage < 1) {
            this.schedulePage = 1;
        }

        const startIndex = (this.schedulePage - 1) * this.schedulePerPage;
        const endIndex = startIndex + this.schedulePerPage;
        const paginatedData = data.slice(startIndex, endIndex);

        let html = `
            <div class="flex items-center justify-between text-sm text-slate-500">
                <p>
                    Menampilkan 
                    <span class="font-bold text-indigo-600">${startIndex + 1}</span>
                    -
                    <span class="font-bold text-indigo-600">${Math.min(endIndex, totalItems)}</span>
                    dari
                    <span class="font-bold text-indigo-600">${totalItems}</span>
                    jadwal
                </p>

                <p class="hidden md:block">
                    Halaman 
                    <span class="font-bold text-violet-600">${this.schedulePage}</span>
                    dari
                    <span class="font-bold text-violet-600">${totalPages}</span>
                </p>
            </div>
        `;

        html += `
            <div class="hidden md:block glass-card overflow-hidden">
                <table class="w-full text-left glass-table">
                    <thead>
                        <tr>
                            <th class="p-4">Mata Kuliah</th>
                            <th class="p-4">Dosen / Kelas</th>
                            <th class="p-4">Waktu</th>
                            <th class="p-4">Ruang & SKS</th>
                            <th class="p-4 text-right">Aksi</th>
                        </tr>
                    </thead>

                    <tbody>
                        ${paginatedData.map(s => `
                            <tr>
                                <td class="p-4 font-medium">${s.course_name || '-'}</td>
                                <td class="p-4 text-sm text-slate-500">${s.lecturer || '-'}</td>
                                <td class="p-4">
                                    <div class="flex items-center gap-2">
                                        <span class="text-[10px] font-bold px-2 py-0.5 rounded-full badge-${(s.day || '').toLowerCase()}">
                                            ${s.day || '-'}
                                        </span>
                                        <span class="text-sm">${s.start_time || '-'} - ${s.end_time || '-'}</span>
                                    </div>
                                </td>
                                <td class="p-4 text-sm">
                                    ${s.room || '-'}
                                    <span class="opacity-50 mx-1">•</span>
                                    ${s.credit || 0} SKS
                                </td>
                                <td class="p-4 text-right">
                                    <button onclick="app.openModal(${s.id})" class="p-2 text-indigo-500 hover:bg-indigo-500/10 rounded-lg transition-colors">
                                        <i class="ph ph-pencil-simple"></i>
                                    </button>

                                    <button onclick="app.openConfirm(${s.id})" class="p-2 text-red-500 hover:bg-red-500/10 rounded-lg transition-colors ml-1">
                                        <i class="ph ph-trash"></i>
                                    </button>
                                </td>
                            </tr>
                        `).join('')}
                    </tbody>
                </table>
            </div>
        `;

        html += `<div class="md:hidden flex flex-col gap-4">`;

        html += paginatedData.map(s => `
            <div class="glass-card p-4 flex flex-col gap-3">
                <div class="flex justify-between items-start">
                    <div>
                        <span class="text-[10px] font-bold px-2 py-0.5 rounded-full badge-${(s.day || '').toLowerCase()} mb-2 inline-block">
                            ${s.day || '-'}
                        </span>

                        <h4 class="font-bold leading-tight text-slate-900">${s.course_name || '-'}</h4>
                    </div>

                    <div class="text-right">
                        <p class="text-xs font-mono font-bold text-indigo-600">${s.start_time || '-'}</p>
                        <p class="text-[10px] text-slate-400">${s.end_time || '-'}</p>
                    </div>
                </div>

                <div class="flex justify-between items-end border-t border-slate-100 pt-3">
                    <div class="text-xs text-slate-500">
                        <p>
                            <i class="ph ph-user text-violet-500 mr-1"></i>
                            ${s.lecturer || '-'}
                        </p>

                        <p class="mt-1">
                            <i class="ph ph-map-pin text-rose-400 mr-1"></i>
                            ${s.room || '-'} • ${s.credit || 0} SKS
                        </p>
                    </div>

                    <div class="flex gap-2">
                        <button onclick="app.openModal(${s.id})" class="p-2 bg-indigo-500/10 text-indigo-600 rounded-lg">
                            <i class="ph ph-pencil-simple"></i>
                        </button>

                        <button onclick="app.openConfirm(${s.id})" class="p-2 bg-red-500/10 text-red-500 rounded-lg">
                            <i class="ph ph-trash"></i>
                        </button>
                    </div>
                </div>
            </div>
        `).join('');

        html += `</div>`;

        html += this.renderSchedulePagination(totalPages);

        container.innerHTML = html;
    },

    renderSchedulePagination(totalPages) {
        if (totalPages <= 1) {
            return "";
        }

        let pageButtons = "";

        for (let i = 1; i <= totalPages; i++) {
            const isActive = i === this.schedulePage;

            pageButtons += `
                <button 
                    onclick="app.goToSchedulePage(${i})"
                    class="w-9 h-9 rounded-xl text-sm font-bold transition-all ${
                        isActive
                            ? 'bg-gradient-to-r from-indigo-600 via-violet-500 to-rose-400 text-white shadow-lg shadow-indigo-900/20'
                            : 'bg-white text-slate-500 border border-slate-200 hover:bg-indigo-50 hover:text-indigo-600'
                    }">
                    ${i}
                </button>
            `;
        }

        return `
            <div class="glass-card p-4 flex flex-col md:flex-row items-center justify-between gap-4">
                <button 
                    onclick="app.prevSchedulePage()"
                    class="px-4 py-2 rounded-xl border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 transition-colors flex items-center gap-2 disabled:opacity-40 disabled:cursor-not-allowed"
                    ${this.schedulePage === 1 ? 'disabled' : ''}>
                    <i class="ph ph-caret-left"></i>
                    Previous
                </button>

                <div class="flex items-center gap-2">
                    ${pageButtons}
                </div>

                <button 
                    onclick="app.nextSchedulePage(${totalPages})"
                    class="px-4 py-2 rounded-xl border border-slate-200 bg-white text-slate-600 hover:bg-slate-50 transition-colors flex items-center gap-2 disabled:opacity-40 disabled:cursor-not-allowed"
                    ${this.schedulePage === totalPages ? 'disabled' : ''}>
                    Next
                    <i class="ph ph-caret-right"></i>
                </button>
            </div>
        `;
    },

    goToSchedulePage(page) {
        this.schedulePage = page;
        this.renderSchedules();
    },

    prevSchedulePage() {
        if (this.schedulePage > 1) {
            this.schedulePage--;
            this.renderSchedules();
        }
    },

    nextSchedulePage(totalPages) {
        if (this.schedulePage < totalPages) {
            this.schedulePage++;
            this.renderSchedules();
        }
    },

    // =========================================================
    // CONFLICTS
    // =========================================================

    renderConflicts() {
        const container = document.getElementById('conflicts-container');

        if (!container) return;

        if (!Array.isArray(this.conflicts) || this.conflicts.length === 0) {
            container.innerHTML = `
                <div class="glass-card border-emerald-500/30 p-8 flex flex-col items-center text-center">
                    <div class="w-16 h-16 rounded-full bg-indigo-500/10 flex items-center justify-center mb-4">
                        <i class="ph ph-check-circle text-4xl text-violet-500"></i>
                    </div>

                    <h3 class="text-xl font-bold mb-1 text-slate-900">Jadwal Aman!</h3>
                    <p class="text-slate-500 text-sm">Tidak ada jadwal yang saling bertabrakan.</p>
                </div>
            `;
            return;
        }

        container.innerHTML = this.conflicts.map(c => `
            <div class="glass-card border-red-500/40 p-4 relative overflow-hidden">
                <div class="absolute left-0 top-0 bottom-0 w-1 bg-gradient-to-b from-red-500 to-rose-400"></div>

                <div class="flex items-start gap-3">
                    <i class="ph ph-warning text-2xl text-red-500 mt-1"></i>

                    <div>
                        <h4 class="font-bold text-red-500 mb-1">Terdeteksi Bentrok</h4>
                        <p class="text-sm text-slate-600 mb-3">${c.message || 'Ada jadwal yang bentrok.'}</p>

                        <div class="flex flex-col gap-2 text-xs">
                            <div class="bg-red-50 p-2 rounded border border-red-100 text-slate-700">
                                <strong>${c.schedule_1?.course_name || '-'}</strong>
                                (${c.schedule_1?.start_time || '-'}-${c.schedule_1?.end_time || '-'})
                            </div>

                            <div class="bg-red-50 p-2 rounded border border-red-100 text-slate-700">
                                <strong>${c.schedule_2?.course_name || '-'}</strong>
                                (${c.schedule_2?.start_time || '-'}-${c.schedule_2?.end_time || '-'})
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        `).join('');
    },

    // =========================================================
    // MODAL JADWAL
    // =========================================================

    openModal(id = null) {
        const modal = document.getElementById('form-modal');
        const content = document.getElementById('modal-content');
        const form = document.getElementById('schedule-form');

        if (!modal || !content || !form) return;

        content.classList.add('modal-card');
        form.reset();

        if (id) {
            document.getElementById('modal-title').textContent = "Edit Jadwal";

            const s = this.schedules.find(x => Number(x.id) === Number(id));

            if (s) {
                document.getElementById('form-id').value = s.id;
                document.getElementById('form-course').value = s.course_name || "";
                document.getElementById('form-lecturer').value = s.lecturer || "";
                document.getElementById('form-day').value = s.day || "";
                document.getElementById('form-room').value = s.room || "";
                document.getElementById('form-credit').value = s.credit || "";
                document.getElementById('form-start').value = s.start_time || "";
                document.getElementById('form-end').value = s.end_time || "";
            }
        } else {
            document.getElementById('modal-title').textContent = "Tambah Jadwal";
            document.getElementById('form-id').value = "";
        }

        modal.classList.remove('hidden');

        setTimeout(() => {
            modal.classList.remove('opacity-0');
            content.classList.remove('scale-95');
        }, 10);
    },

    closeModal() {
        const modal = document.getElementById('form-modal');
        const content = document.getElementById('modal-content');

        if (!modal || !content) return;

        modal.classList.add('opacity-0');
        content.classList.add('scale-95');

        setTimeout(() => {
            modal.classList.add('hidden');
        }, 300);
    },

    async submitForm(e) {
        e.preventDefault();

        const start = document.getElementById('form-start').value;
        const end = document.getElementById('form-end').value;

        if (start >= end) {
            this.showToast('Jam selesai harus lebih besar dari jam mulai.', 'error');
            return;
        }

        const btn = document.getElementById('form-submit-btn');

        if (btn) {
            btn.innerHTML = `<i class="ph ph-spinner animate-spin"></i> Menyimpan...`;
            btn.disabled = true;
        }

        const id = document.getElementById('form-id').value;

        const body = {
            course_name: document.getElementById('form-course').value.trim(),
            lecturer: document.getElementById('form-lecturer').value.trim(),
            day: document.getElementById('form-day').value,
            room: document.getElementById('form-room').value.trim(),
            credit: parseInt(document.getElementById('form-credit').value, 10) || 0,
            start_time: start,
            end_time: end
        };

        try {
            const method = id ? 'PUT' : 'POST';
            const url = id ? `${this.apiBase}/${id}` : this.apiBase;

            const res = await fetch(url, {
                method,
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(body)
            });

            const json = await res.json();

            if (!res.ok || !json.success) {
                throw new Error(json.message || 'Gagal menyimpan jadwal.');
            }

            this.showToast('Jadwal berhasil disimpan.', 'success');
            this.closeModal();

            await this.loadAllData();
            this.schedulePage = 1;
            this.switchTab('schedules');
        } catch (error) {
            this.showToast(error.message || 'Terjadi kesalahan sistem.', 'error');
        } finally {
            if (btn) {
                btn.innerHTML = `Simpan`;
                btn.disabled = false;
            }
        }
    },

    // =========================================================
    // DELETE
    // =========================================================

    openConfirm(id) {
        this.deleteIdTarget = id;

        const modal = document.getElementById('confirm-modal');
        const content = document.getElementById('confirm-content');

        if (!modal || !content) return;

        content.classList.add('modal-card');

        modal.classList.remove('hidden');

        setTimeout(() => {
            modal.classList.remove('opacity-0');
            content.classList.remove('scale-95');
        }, 10);
    },

    closeConfirm() {
        this.deleteIdTarget = null;

        const modal = document.getElementById('confirm-modal');
        const content = document.getElementById('confirm-content');

        if (!modal || !content) return;

        modal.classList.add('opacity-0');
        content.classList.add('scale-95');

        setTimeout(() => {
            modal.classList.add('hidden');
        }, 200);
    },

    setupConfirm() {
        const confirmBtn = document.getElementById('confirm-btn');

        if (!confirmBtn) return;

        confirmBtn.addEventListener('click', async () => {
            if (!this.deleteIdTarget) return;

            confirmBtn.innerHTML = `<i class="ph ph-spinner animate-spin"></i>`;
            confirmBtn.disabled = true;

            try {
                const res = await fetch(`${this.apiBase}/${this.deleteIdTarget}`, {
                    method: 'DELETE'
                });

                const json = await res.json();

                if (!res.ok || !json.success) {
                    throw new Error(json.message || 'Gagal menghapus jadwal.');
                }

                this.showToast('Jadwal berhasil dihapus.', 'success');
                this.closeConfirm();

                await this.loadAllData();

                const totalPages = Math.ceil(this.schedules.length / this.schedulePerPage);
                if (this.schedulePage > totalPages) {
                    this.schedulePage = Math.max(totalPages, 1);
                }

                this.switchTab('schedules');
            } catch (err) {
                this.showToast(err.message || 'Gagal menghapus jadwal.', 'error');
            } finally {
                confirmBtn.innerHTML = `Hapus`;
                confirmBtn.disabled = false;
            }
        });
    },

    // =========================================================
    // UI HELPERS
    // =========================================================

    showSkeletonDashboard() {
        const c = document.getElementById('dash-metrics');

        if (!c) return;

        c.innerHTML = Array(6)
            .fill(`<div class="glass-card h-28 animate-pulse bg-white/80"></div>`)
            .join('');
    },

    showSkeletonSchedules() {
        const c = document.getElementById('schedule-list-container');

        if (!c) return;

        c.innerHTML = `<div class="glass-card h-64 animate-pulse bg-white/80 w-full"></div>`;
    },

    showToast(message, type = 'success') {
        const container = document.getElementById('toast-container');

        if (!container) return;

        const toast = document.createElement('div');

        const icon = type === 'success'
            ? 'ph-check-circle text-violet-500'
            : 'ph-x-circle text-red-500';

        const border = type === 'success'
            ? 'border-indigo-200'
            : 'border-red-200';

        toast.className = `glass-card ${border} p-4 flex items-center gap-3 shadow-lg toast-enter min-w-[250px] bg-white`;

        toast.innerHTML = `
            <i class="ph ${icon} text-xl"></i>
            <span class="text-sm font-medium text-slate-700">${message}</span>
        `;

        container.appendChild(toast);

        setTimeout(() => {
            toast.classList.replace('toast-enter', 'toast-exit');

            setTimeout(() => {
                toast.remove();
            }, 300);
        }, 3000);
    },

    // =========================================================
    // DUMMY FALLBACK
    // =========================================================

    getDummyData(url) {
        const dSchedules = [
            {
                id: 1,
                course_name: "Pemrograman Web",
                lecturer: "Budi, M.Kom",
                day: "Senin",
                start_time: "08:00",
                end_time: "10:30",
                room: "L-301",
                credit: 3
            },
            {
                id: 2,
                course_name: "Basis Data",
                lecturer: "Siti, S.T",
                day: "Senin",
                start_time: "09:00",
                end_time: "11:30",
                room: "L-302",
                credit: 3
            },
            {
                id: 3,
                course_name: "Kecerdasan Buatan",
                lecturer: "Dr. Joko",
                day: "Rabu",
                start_time: "13:00",
                end_time: "15:30",
                room: "L-101",
                credit: 3
            }
        ];

        if (url.includes('conflicts')) {
            return [
                {
                    message: "⚠️ Bentrok: 'Pemrograman Web' dan 'Basis Data' di hari Senin",
                    schedule_1: dSchedules[0],
                    schedule_2: dSchedules[1]
                }
            ];
        }

        if (url.includes('analysis')) {
            return {
                total_schedules: 3,
                total_credits: 9,
                total_duration_minutes: 450,
                busiest_day: "Senin",
                emptiest_day: "Selasa",
                longest_course: dSchedules[0],
                shortest_course: dSchedules[2],
                schedules_per_day: {
                    Senin: 2,
                    Rabu: 1
                }
            };
        }

        return dSchedules;
    }
};

document.addEventListener('DOMContentLoaded', () => {
    app.init();
});