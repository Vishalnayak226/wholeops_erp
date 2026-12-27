// Ask 170 group E: the HR people pages - analytics, certificates that expire,
// accepting an offer and making a login from a finished onboarding checklist.
// 556.9 added New joiner: the employee and their login from one form.
// 288.2: each is its own page (hr:people, hr:certificates, hr:accept-offer,
// hr:onboarding-login). Positions, openings, applicants, offers, disciplinary
// cases and holiday calendars are ordinary doctype lists and forms.
const esc = s => String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

async function getJSON(url) {
  const res = await apiFetch(url);
  if (!res || !res.ok) { if (res) await showApiError(res, 'Failed to load.', 'Load Failed'); return []; }
  return (await res.json()) || []; // an empty list comes back as null (200.2: People threw on a tenant with no employees)
}

async function post(url, body, out) {
  const res = await apiFetch(url, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body || {}) });
  if (!res || !res.ok) { if (res) await showApiError(res, 'Action failed.', 'Action Failed'); return; }
  const data = await res.json();
  out.textContent = data.employee_id ? `Done. Employee ${data.employee_id} created (Inactive).`
    : data.request_id ? 'Login made. It waits for approval.' : data.username ? `Login ${data.username} made. They set a password with Forgot password.` : 'Done.';
}

// The page title sits above the panel, as on the other HR pages (view-hr-pay-extras.js).
function peoplePanel(container, name, html) {
  const head = document.createElement('div');
  head.className = 'page-header';
  head.innerHTML = `<div class="page-title-section"><h1 class="page-title">${esc(name)}</h1></div>`;
  container.appendChild(head);
  const panel = document.createElement('div');
  panel.className = 'table-panel';
  panel.style.padding = '24px';
  panel.innerHTML = html;
  container.appendChild(panel);
  return id => panel.querySelector('#' + id);
}

async function renderHRPeopleTab(container) {
  const $ = peoplePanel(container, 'People analytics', `
    <div class="form-group hr-w220"><label class="form-label" for="hrp-group">Group by</label>
      <select id="hrp-group" class="form-input"><option value="department">Department</option><option value="location">Location</option><option value="position">Position</option></select></div>
    <table><thead><tr><th>Group</th><th>Headcount</th><th>Joiners</th><th>Leavers</th><th>Attrition %</th></tr></thead><tbody id="hrp-analytics"></tbody></table>`);
  const load = async () => {
    const rows = await getJSON('/api/v1/hr/people-analytics?group_by=' + encodeURIComponent($('hrp-group').value));
    $('hrp-analytics').innerHTML = rows.length ? rows.map(r => `<tr><td>${esc(r.group)}</td><td>${r.headcount}</td><td>${r.joiners}</td><td>${r.leavers}</td><td>${r.attrition_pct}</td></tr>`).join('')
      : '<tr><td colspan="5">No employees.</td></tr>';
  };
  $('hrp-group').addEventListener('change', load);
  await load();
}

async function renderHRCertificatesTab(container) {
  const $ = peoplePanel(container, 'Certificates expiring', `
    <div class="form-group hr-w220"><label class="form-label" for="hrp-days">Next days</label>
      <input id="hrp-days" class="form-input" type="number" value="30"></div>
    <table><thead><tr><th>Employee</th><th>Program</th><th>Certificate</th><th>Valid until</th><th>Days left</th></tr></thead><tbody id="hrp-certs"></tbody></table>`);
  const load = async () => {
    const rows = await getJSON('/api/v1/hr/certificates-expiring?days=' + encodeURIComponent($('hrp-days').value || 30));
    $('hrp-certs').innerHTML = rows.length ? rows.map(r => `<tr><td>${esc(r.employee_id)}</td><td>${esc(r.program_id)}</td><td>${esc(r.certificate_no)}</td><td>${esc(r.valid_until)}</td><td>${r.days_left}</td></tr>`).join('')
      : '<tr><td colspan="5">Nothing expires in this time.</td></tr>';
  };
  $('hrp-days').addEventListener('change', load);
  await load();
}

function renderHRAcceptOfferTab(container) {
  const $ = peoplePanel(container, 'Accept offer', `
    <div class="form-group hr-w320"><label class="form-label" for="hrp-offer">Offer id</label><input id="hrp-offer" class="form-input"></div>
    <div><button class="btn btn-primary" id="hrp-accept">Accept</button></div>
    <div id="hrp-msg" class="hr-muted hr-mt12"></div>`);
  $('hrp-accept').addEventListener('click', () => post('/api/v1/hr/job-offers/' + encodeURIComponent($('hrp-offer').value.trim()) + '/accept', {}, $('hrp-msg')));
}

function renderHROnboardingLoginTab(container) {
  const $ = peoplePanel(container, 'Login from onboarding', `
    <div class="form-group hr-w320"><label class="form-label" for="hrp-onb">Checklist id</label><input id="hrp-onb" class="form-input"></div>
    <div class="form-group hr-w320"><label class="form-label" for="hrp-role">Role</label><input id="hrp-role" class="form-input"></div>
    <div><button class="btn btn-primary" id="hrp-login">Create login</button></div>
    <div id="hrp-msg" class="hr-muted hr-mt12"></div>`);
  $('hrp-login').addEventListener('click', () => post('/api/v1/hr/onboarding/' + encodeURIComponent($('hrp-onb').value.trim()) + '/create-login', { role: $('hrp-role').value.trim() }, $('hrp-msg')));
}

// 556.9: the employee is saved as any other record, then the login is made for
// it. When only the login is refused, the page keeps the employee and the
// button becomes Make login, so nobody is added twice.
async function renderHRJoinerTab(container) {
  const [departments, stores, roles] = await Promise.all([getJSON('/api/v1/doc/Department'), getJSON('/api/v1/admin/users/stores'), getJSON('/api/v1/admin/roles')]);
  const list = (rows, first) => `<option value="">${first}</option>` + rows.map(([v, label]) => `<option value="${esc(v)}">${esc(label)}</option>`).join('');
  const field = (id, label, html) => `<div class="form-group hr-w320"><label class="form-label" for="${id}">${label}</label>${html}</div>`;
  const text = (id, label, more = '') => field(id, label, `<input id="${id}" class="form-input" autocomplete="off" ${more}>`);
  const $ = peoplePanel(container, 'New joiner', `
    <form id="hrj-form" novalidate>
      <fieldset id="hrj-person" class="hrj-grid"><legend class="hrj-legend">Employee</legend>
        ${text('hrj-name', 'Name<span class="required">*</span>')}
        ${field('hrj-department', 'Department<span class="required">*</span>', `<select id="hrj-department" class="form-select">${list(departments.filter(d => d.status !== 'Inactive').map(d => [d.id, d.name || d.id]), 'Choose')}</select>`)}
        ${field('hrj-location', 'Store', `<select id="hrj-location" class="form-select">${list((stores.stores || []).map(s => [s.code, s.name]), 'Choose')}</select>`)}
        ${text('hrj-designation', 'Designation')}
        ${text('hrj-manager', 'Manager')}
        ${field('hrj-joined', 'Joining date', `<input id="hrj-joined" class="form-input" type="date" value="${todayISO()}">`)}
      </fieldset>
      <label class="hrj-check"><input type="checkbox" id="hrj-login"> Give a login</label>
      <fieldset id="hrj-access" class="hrj-grid" hidden><legend class="hrj-legend">Login</legend>
        ${field('hrj-role', 'Role<span class="required">*</span>', `<select id="hrj-role" class="form-select">${list(roles.filter(r => r !== 'Super Admin').map(r => [r, r]), 'Choose')}</select>`)}
        ${text('hrj-email', 'Email<span class="required">*</span>', 'type="email"')}
        ${text('hrj-username', 'Username', 'placeholder="Employee code"')}
      </fieldset>
      <button type="submit" class="btn btn-primary" id="hrj-save" data-does="create Employee">Save</button>
      <div id="hrj-say" role="status" class="hr-mt12"></div>
    </form>`);
  const value = id => $(id).value.trim();
  const say = (words, bad) => { $('hrj-say').className = bad ? 'login-error hr-mt12' : 'hr-mt12'; $('hrj-say').textContent = words; };
  attachLinkTypeahead($('hrj-manager'), 'Employee');
  $('hrj-login').addEventListener('change', e => { $('hrj-access').hidden = !e.target.checked; });

  let employee = ''; // the code of the one saved from this form
  async function save() {
    const login = $('hrj-login').checked;
    const missing = [['hrj-name', 'the name'], ['hrj-department', 'the department'], ...(login ? [['hrj-location', 'the store'], ['hrj-role', 'the role'], ['hrj-email', 'the email']] : [])].find(([id]) => !value(id));
    if (missing) { say(`Fill ${missing[1]}.`, true); $(missing[0]).focus(); return; }
    if (!employee) {
      const res = await apiFetch('/api/v1/doc/Employee', { method: 'POST', body: JSON.stringify({ name: value('hrj-name'), department: value('hrj-department'), location: value('hrj-location'),
        designation: value('hrj-designation'), manager: value('hrj-manager'), date_of_joining: value('hrj-joined'), status: 'Active' }) });
      if (!res) return;
      if (!res.ok) { say(await getErrorMessage(res, 'Not saved.'), true); return; }
      const saved = await res.json();
      const doc = await apiFetch(`/api/v1/doc/Employee/${encodeURIComponent(saved.id)}`);
      employee = (doc && doc.ok && (await doc.json()).code) || saved.id;
      $('hrj-person').disabled = true;
    }
    let made = '';
    if (login) {
      const res = await apiFetch(`/api/v1/hr/employees/${encodeURIComponent(employee)}/create-login`, { method: 'POST', body: JSON.stringify({ role: value('hrj-role'), email: value('hrj-email'), username: value('hrj-username') }) });
      if (!res || !res.ok) {
        say(`Employee ${employee} saved. No login yet: ${res ? await getErrorMessage(res, 'not made.') : 'no answer.'}`, true);
        return;
      }
      const l = await res.json();
      made = l.request_id ? ` Login ${l.username} waits for approval.` : ` Login ${l.username} made; they set a password with Forgot password.`;
    }
    say(`${value('hrj-name')} added as ${employee}.${made}`);
    $('hrj-access').disabled = $('hrj-login').disabled = true;
    const next = document.createElement('button');
    next.type = 'button'; next.className = 'btn btn-outline'; next.textContent = 'Add another';
    next.addEventListener('click', () => renderView('hr:joiner'));
    $('hrj-save').replaceWith(next);
    next.focus();
  }
  $('hrj-form').addEventListener('submit', e => { e.preventDefault(); 
    const b = $('hrj-save');
    if (b) guardAgainstDoubleSubmit(b, 'Saving...', save).then(() => { if (employee) b.textContent = 'Make login'; });
  });
}

adoptCss('hr-joiner-css', `
.hrj-grid { display: flex; flex-wrap: wrap; gap: 12px 16px; border: 0; padding: 0; margin: 0 0 16px; min-width: 0; }
.hrj-grid[hidden] { display: none; }
.hrj-grid .form-group { flex: 1 1 220px; margin: 0; }
.hrj-legend { font-weight: 600; padding: 0 0 8px; }
.hrj-check { display: flex; gap: 8px; align-items: center; margin-bottom: 16px; }
`);

export { renderHRJoinerTab, renderHRPeopleTab, renderHRCertificatesTab, renderHRAcceptOfferTab, renderHROnboardingLoginTab };
