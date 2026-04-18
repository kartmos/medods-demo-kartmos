package docs

import "net/http"

func (h *Handler) ServeAppUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(appUIHTML)
}

var appUIHTML = []byte(`<!doctype html>
<html lang="ru">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Task Manager</title>
<style>
*,*::before,*::after{box-sizing:border-box;margin:0;padding:0}
body{font-family:system-ui,sans-serif;background:#0f172a;color:#e2e8f0;min-height:100vh}
header{background:#1e293b;border-bottom:1px solid #334155;padding:.75rem 1.5rem;display:flex;align-items:center;gap:1rem}
header h1{font-size:1.2rem;font-weight:700;color:#f8fafc}
header a{color:#94a3b8;font-size:.8rem;text-decoration:none}
header a:hover{color:#60a5fa}
.layout{max-width:1500px;margin:0 auto;padding:1.25rem 1.5rem;display:grid;grid-template-columns:1fr 390px;gap:1.25rem}
.card{background:#1e293b;border:1px solid #334155;border-radius:10px;padding:1.25rem}
h2{font-size:.8rem;font-weight:600;color:#64748b;text-transform:uppercase;letter-spacing:.06em;margin-bottom:.9rem}
table{width:100%;border-collapse:collapse;font-size:.82rem}
th{text-align:left;padding:.45rem .6rem;color:#475569;font-weight:500;border-bottom:1px solid #334155;white-space:nowrap}
td{padding:.5rem .6rem;border-bottom:1px solid #1e293b;vertical-align:top;word-break:break-word}
tr:hover td{background:#1c2a3a}
.badge{display:inline-block;padding:1px 7px;border-radius:99px;font-size:.72rem;font-weight:600}
.s-new{background:#1e3a8a;color:#bfdbfe}.s-in_progress{background:#713f12;color:#fef08a}.s-done{background:#14532d;color:#86efac}
.r-daily{background:#4c1d95;color:#ddd6fe}.r-weekly{background:#1e3a8a;color:#bfdbfe}.r-monthly{background:#064e3b;color:#6ee7b7}
.virtual-badge{background:#7c2d12;color:#fdba74;padding:1px 6px;border-radius:4px;font-size:.7rem}
.mat-badge{background:#1e3a8a;color:#93c5fd;padding:1px 6px;border-radius:4px;font-size:.7rem}
.btn-icon{background:none;border:none;cursor:pointer;padding:3px 6px;border-radius:5px;font-size:.78rem;color:#64748b}
.btn-icon:hover{background:#334155;color:#e2e8f0}
.btn-icon.del{color:#f87171}.btn-icon.del:hover{background:#7f1d1d}
.form-row{margin-bottom:.75rem}
label{display:block;font-size:.75rem;color:#94a3b8;margin-bottom:.25rem}
input,select,textarea{width:100%;background:#0f172a;border:1px solid #334155;border-radius:7px;padding:.45rem .65rem;color:#e2e8f0;font-size:.82rem;outline:none}
input:focus,select:focus,textarea:focus{border-color:#3b82f6}
textarea{resize:vertical;min-height:52px}
.btn{width:100%;padding:.55rem 1rem;border:none;border-radius:7px;font-size:.82rem;font-weight:600;cursor:pointer}
.btn:hover{opacity:.85}
.btn-primary{background:#3b82f6;color:#fff}
.btn-danger{background:#ef4444;color:#fff;margin-top:.4rem}
.msg{padding:.45rem .65rem;border-radius:7px;font-size:.78rem;margin-top:.6rem}
.ok{background:#14532d;color:#86efac}.err{background:#7f1d1d;color:#fca5a5}
.grid2{display:grid;grid-template-columns:1fr 1fr;gap:.6rem}
.period-bar{display:flex;gap:.5rem;margin-bottom:1rem;flex-wrap:wrap;align-items:center}
.period-btn{background:#1e293b;border:1px solid #334155;color:#94a3b8;padding:.35rem .8rem;border-radius:7px;font-size:.8rem;cursor:pointer;white-space:nowrap}
.period-btn:hover,.period-btn.active{background:#3b82f6;border-color:#3b82f6;color:#fff}
.period-range{display:flex;gap:.4rem;align-items:center;font-size:.78rem;color:#64748b}
.period-range input{width:140px;padding:.3rem 1.8rem .3rem .5rem}
.refresh{margin-left:auto;background:#334155;border:none;color:#94a3b8;border-radius:7px;padding:.3rem .7rem;font-size:.78rem;cursor:pointer}
.refresh:hover{background:#3b82f6;color:#fff}
.empty{color:#475569;text-align:center;padding:2rem}
/* weekday checkboxes */
.wday-grid{display:grid;grid-template-columns:repeat(7,1fr);gap:.3rem;margin-top:.3rem}
.wday-grid label{font-size:.7rem;text-align:center;cursor:pointer;background:#0f172a;border:1px solid #334155;border-radius:5px;padding:.3rem .1rem;display:flex;flex-direction:column;align-items:center;gap:.15rem;color:#94a3b8;width:auto;margin:0}
.wday-grid label:hover{border-color:#3b82f6;color:#e2e8f0}
.wday-grid input[type=checkbox]{width:auto;margin:0}
/* radio options */
.radio-opts{display:flex;flex-direction:column;gap:.35rem;margin-top:.3rem}
.radio-opts label{display:flex;align-items:center;gap:.5rem;font-size:.8rem;color:#94a3b8;cursor:pointer;width:auto;margin:0}
.radio-opts input[type=radio]{width:auto;margin:0}
/* mday custom grid */
.mday-grid{display:grid;grid-template-columns:repeat(8,1fr);gap:.25rem;margin-top:.5rem}
.mday-grid label{font-size:.7rem;text-align:center;cursor:pointer;background:#0f172a;border:1px solid #334155;border-radius:4px;padding:.2rem;display:flex;flex-direction:column;align-items:center;gap:.1rem;color:#94a3b8;width:auto;margin:0}
.mday-grid label:hover{border-color:#3b82f6}
.mday-grid input[type=checkbox]{width:auto;margin:0}
.section-label{font-size:.75rem;color:#94a3b8;margin-bottom:.2rem;display:block}
@media(max-width:900px){.layout{grid-template-columns:1fr}}
</style>
</head>
<body>
<header>
  <h1>Task Manager</h1>
  <a href="/swagger/" target="_blank">Swagger</a>
</header>
<div class="layout">

<!-- LEFT: task list -->
<div class="card">
  <div class="period-bar">
    <button class="period-btn" id="btnWeek" onclick="selectPeriod('week')">Неделя</button>
    <button class="period-btn" id="btnMonth" onclick="selectPeriod('month')">Месяц</button>
    <button class="period-btn" id="btnAll" onclick="selectPeriod('all')">Все задачи</button>
    <div class="period-range">
      <input type="date" id="fromDate"> – <input type="date" id="toDate">
      <button class="period-btn" onclick="loadByRange()">Показать</button>
    </div>
    <button class="refresh" onclick="reloadCurrent()">↻</button>
  </div>
  <div id="taskWrap"><div class="empty">Выберите период</div></div>
</div>

<!-- RIGHT: forms -->
<div style="display:flex;flex-direction:column;gap:1rem">

  <!-- Create -->
  <div class="card">
    <h2>Создать задачу</h2>
    <form id="createForm" onsubmit="submitCreate(event)">
      <div class="form-row"><label>Название *</label><input name="title" required></div>
      <div class="form-row"><label>Описание</label><textarea name="description"></textarea></div>
      <div class="grid2">
        <div class="form-row">
          <label>Статус</label>
          <select name="status">
            <option value="new">Новая</option>
            <option value="in_progress">В процессе</option>
            <option value="done">Выполнена</option>
          </select>
        </div>
        <div class="form-row">
          <label>Повторяемость</label>
          <select name="repeatable" id="createRepeatable" onchange="onRepChange(this.value)">
            <option value="none">Без повторов</option>
            <option value="daily">Ежедневная</option>
            <option value="weekly">Еженедельная</option>
            <option value="monthly">Ежемесячная</option>
          </select>
        </div>
      </div>

      <!-- deadline: required for none, optional for repeatable (base time-of-day) -->
      <div id="deadlineRow" class="form-row">
        <label id="deadlineLabel">Дедлайн</label>
        <input name="deadline" type="datetime-local">
        <span id="deadlineHint" style="font-size:.72rem;color:#64748b;margin-top:.2rem;display:block">Дата — старт задачи; время — базовое время для виртуальных повторов</span>
      </div>

      <!-- weekly: checkboxes Mon–Sun, values 1..7 -->
      <div id="wdaySection" style="display:none" class="form-row">
        <span class="section-label">Дни недели</span>
        <div class="wday-grid">
          <label><input type="checkbox" name="wday" value="1"><span>Пн</span></label>
          <label><input type="checkbox" name="wday" value="2"><span>Вт</span></label>
          <label><input type="checkbox" name="wday" value="3"><span>Ср</span></label>
          <label><input type="checkbox" name="wday" value="4"><span>Чт</span></label>
          <label><input type="checkbox" name="wday" value="5"><span>Пт</span></label>
          <label><input type="checkbox" name="wday" value="6"><span>Сб</span></label>
          <label><input type="checkbox" name="wday" value="7"><span>Вс</span></label>
        </div>
      </div>

      <!-- daily: Каждый день / Чётные / Нечётные -->
      <div id="dailySection" style="display:none" class="form-row">
        <span class="section-label">Периодичность</span>
        <div class="radio-opts">
          <label><input type="radio" name="dailyMode" value="every" checked> Каждый день</label>
          <label><input type="radio" name="dailyMode" value="even"> Чётные дни (2,4,...,30)</label>
          <label><input type="radio" name="dailyMode" value="odd"> Нечётные дни (1,3,...,31)</label>
        </div>
      </div>

      <!-- monthly: Чётные / Нечётные / Выбрать числа -->
      <div id="monthlySection" style="display:none" class="form-row">
        <span class="section-label">Дни месяца</span>
        <div class="radio-opts">
          <label><input type="radio" name="monthlyMode" value="even" checked> Чётные дни (2,4,...,30)</label>
          <label><input type="radio" name="monthlyMode" value="odd"> Нечётные дни (1,3,...,31)</label>
          <label><input type="radio" name="monthlyMode" value="custom" onchange="showMdayGrid(true)"> Выбрать числа</label>
        </div>
        <div id="customMdayGrid" style="display:none">
          <div class="mday-grid" id="mdayGrid"></div>
        </div>
      </div>

      <button type="submit" class="btn btn-primary" style="margin-top:.75rem">Создать</button>
      <div id="createMsg"></div>
    </form>
  </div>

  <!-- Edit / occurrence -->
  <div class="card">
    <h2>Редактировать / Удалить</h2>
    <div style="display:flex;gap:.4rem;margin-bottom:.75rem">
      <input id="editId" type="number" placeholder="ID задачи" min="1" style="flex:1">
      <button onclick="loadForEdit()" style="background:#334155;border:none;color:#e2e8f0;padding:.45rem .9rem;border-radius:7px;cursor:pointer">Загрузить</button>
    </div>
    <div id="editBlock" style="display:none">
      <form id="editForm" onsubmit="submitUpdate(event)">
        <input type="hidden" id="editMode" value="update">
        <input type="hidden" id="editParentId" value="">
        <input type="hidden" id="editOccDate" value="">
        <input type="hidden" id="editHasSchedule" value="">
        <div class="form-row"><label>Название *</label><input name="title" required></div>
        <div class="form-row"><label>Описание</label><textarea name="description"></textarea></div>
        <div class="grid2">
          <div class="form-row">
            <label>Статус</label>
            <select name="status">
              <option value="new">new</option>
              <option value="in_progress">in_progress</option>
              <option value="done">done</option>
            </select>
          </div>
          <div class="form-row">
            <label>Повторяемость</label>
            <select name="repeatable">
              <option value="none">none</option>
              <option value="daily">daily</option>
              <option value="weekly">weekly</option>
              <option value="monthly">monthly</option>
            </select>
          </div>
        </div>
        <div class="form-row"><label>Дедлайн</label><input name="deadline" type="datetime-local"></div>
        <button type="submit" class="btn btn-primary">Сохранить</button>
        <button type="button" class="btn btn-danger" onclick="deleteTask()">Удалить</button>
      </form>
    </div>
    <div id="editMsg"></div>
  </div>

</div><!-- right -->
</div><!-- layout -->

<script>
const API = '/api/v1/tasks';
let currentPeriod = null;

const EVEN_DAYS = [2,4,6,8,10,12,14,16,18,20,22,24,26,28,30];
const ODD_DAYS  = [1,3,5,7,9,11,13,15,17,19,21,23,25,27,29,31];

// ── Период ──────────────────────────────────────────────────
function selectPeriod(mode) {
  const now = new Date();
  let from, to;
  if (mode === 'week') {
    const dow = (now.getDay() + 6) % 7;
    from = new Date(now); from.setDate(now.getDate() - dow);
    to = new Date(from); to.setDate(from.getDate() + 6);
  } else if (mode === 'month') {
    from = new Date(now.getFullYear(), now.getMonth(), 1);
    to   = new Date(now.getFullYear(), now.getMonth() + 1, 0);
  } else {
    currentPeriod = null;
    setActive('btnAll');
    loadAll();
    return;
  }
  currentPeriod = { from: fmtDate(from), to: fmtDate(to) };
  document.getElementById('fromDate').value = currentPeriod.from;
  document.getElementById('toDate').value   = currentPeriod.to;
  setActive(mode === 'week' ? 'btnWeek' : 'btnMonth');
  loadPeriod(currentPeriod.from, currentPeriod.to);
}

function loadByRange() {
  const from = document.getElementById('fromDate').value;
  const to   = document.getElementById('toDate').value;
  if (!from || !to) { showWrap('<div class="empty">Введите обе даты</div>'); return; }
  currentPeriod = { from, to };
  setActive(null);
  loadPeriod(from, to);
}

function reloadCurrent() {
  currentPeriod ? loadPeriod(currentPeriod.from, currentPeriod.to) : loadAll();
}

function setActive(id) {
  ['btnWeek','btnMonth','btnAll'].forEach(b => document.getElementById(b).classList.remove('active'));
  if (id) document.getElementById(id).classList.add('active');
}

// ── Загрузка и отрисовка ────────────────────────────────────
async function loadPeriod(from, to) {
  try {
    const r = await fetch(API + '?from=' + from + '&to=' + to);
    const data = await r.json();
    r.ok ? renderPeriod(data) : showWrap('<div class="empty">Ошибка: ' + esc(data.error) + '</div>');
  } catch { showWrap('<div class="empty">Ошибка сети</div>'); }
}

async function loadAll() {
  try {
    const r = await fetch(API + '?details=true');
    const data = await r.json();
    r.ok ? renderAll(data) : showWrap('<div class="empty">Ошибка</div>');
  } catch { showWrap('<div class="empty">Ошибка сети</div>'); }
}

function renderPeriod(items) {
  if (!items?.length) { showWrap('<div class="empty">Задач за период нет</div>'); return; }
  let h = '<table><thead><tr><th>Дата</th><th>Название</th><th>Статус</th><th>Тип</th><th>Дедлайн</th><th>ID</th><th></th></tr></thead><tbody>';
  for (const t of items) {
    const typeTag = t.virtual
      ? '<span class="virtual-badge">virtual</span>'
      : (t.parent_id ? '<span class="mat-badge">mat.</span>' : '');
    h += '<tr>'
      + '<td>' + (t.deadline ? new Date(t.deadline).toLocaleDateString('ru') : '—') + '</td>'
      + '<td><b>' + esc(t.title) + '</b>' + (t.description ? '<br><span style="color:#475569;font-size:.75em">' + esc(t.description) + '</span>' : '') + '</td>'
      + '<td>' + sBadge(t.status) + '</td>'
      + '<td>' + rBadge(t.repeatable) + ' ' + typeTag + '</td>'
      + '<td style="font-size:.75em">' + fmtDt(t.deadline) + '</td>'
      + '<td style="font-size:.75em">' + (t.id != null ? '#'+t.id : 'src:'+t.source_task_id) + '</td>'
      + '<td>' + editBtnPeriod(t) + '</td>'
      + '</tr>';
  }
  showWrap(h + '</tbody></table>');
}

function renderAll(items) {
  if (!items?.length) { showWrap('<div class="empty">Задач нет</div>'); return; }
  let h = '<table><thead><tr><th>ID</th><th>Название</th><th>Повтор</th><th>Дедлайн</th><th>Создано</th><th></th></tr></thead><tbody>';
  for (const t of items) {
    h += '<tr>'
      + '<td>' + t.id + '</td>'
      + '<td><b>' + esc(t.title) + '</b>' + (t.description ? '<br><span style="color:#475569;font-size:.75em">' + esc(t.description) + '</span>' : '') + '</td>'
      + '<td>' + repeatInfo(t) + '</td>'
      + '<td style="font-size:.75em">' + fmtDt(t.deadline) + '</td>'
      + '<td style="font-size:.75em">' + fmtDt(t.created_at) + '</td>'
      + '<td><button class="btn-icon" onclick="prefillById(' + t.id + ')">✏</button>'
      +     '<button class="btn-icon del" onclick="quickDel(' + t.id + ')">✕</button></td>'
      + '</tr>';
  }
  showWrap(h + '</tbody></table>');
}

function editBtnPeriod(t) {
  if (t.virtual)
    return '<button class="btn-icon" onclick=\'prefillVirtual(' + JSON.stringify(t).replace(/'/g,"&#39;") + ')\'>✏</button>';
  if (t.id != null)
    return '<button class="btn-icon" onclick="prefillById(' + t.id + ')">✏</button>'
         + '<button class="btn-icon del" onclick="quickDel(' + t.id + ')">✕</button>';
  return '';
}

// ── Редактирование ──────────────────────────────────────────
async function prefillById(id) {
  document.getElementById('editId').value = id;
  await loadForEdit();
}

function prefillVirtual(t) {
  document.getElementById('editId').value = t.source_task_id;
  document.getElementById('editMode').value = 'occurrence';
  document.getElementById('editParentId').value = t.source_task_id;
  document.getElementById('editOccDate').value = t.deadline ? new Date(t.deadline).toISOString().slice(0,10) : '';
  const f = document.getElementById('editForm');
  f.title.value = t.title || '';
  f.description.value = t.description || '';
  f.status.value = t.status || 'new';
  f.repeatable.value = t.repeatable || 'none';
  f.deadline.value = t.deadline ? new Date(t.deadline).toISOString().slice(0,16) : '';
  document.getElementById('editBlock').style.display = 'block';
  document.getElementById('editMsg').textContent = '';
  document.getElementById('editBlock').scrollIntoView({behavior:'smooth'});
}

async function loadForEdit() {
  const id = document.getElementById('editId').value;
  if (!id) return;
  const msg = document.getElementById('editMsg');
  try {
    const r = await fetch(API + '/' + id);
    const data = await r.json();
    if (!r.ok) { msg.className='msg err'; msg.textContent=data.error||'Not found'; document.getElementById('editBlock').style.display='none'; return; }
    document.getElementById('editMode').value = 'update';
    document.getElementById('editParentId').value = '';
    document.getElementById('editOccDate').value = '';
    // Track whether the response included schedule fields.
    // publicTaskDTO omits them; if present, populate and allow editing.
    const hasSchedule = data.repeatable !== undefined;
    document.getElementById('editHasSchedule').value = hasSchedule ? '1' : '';
    const f = document.getElementById('editForm');
    f.title.value = data.title || '';
    f.description.value = data.description || '';
    f.status.value = data.status || 'new';
    if (hasSchedule) {
      f.repeatable.value = data.repeatable || 'none';
      f.deadline.value = data.deadline ? new Date(data.deadline).toISOString().slice(0,16) : '';
    } else {
      // Leave repeatable/deadline unchanged so PUT does not inadvertently reset them.
      f.repeatable.value = 'none';
      f.deadline.value = '';
    }
    document.getElementById('editBlock').style.display = 'block';
    msg.textContent = '';
  } catch(e) { msg.className='msg err'; msg.textContent=String(e); }
}

async function submitUpdate(e) {
  e.preventDefault();
  const mode = document.getElementById('editMode').value;
  const id   = document.getElementById('editId').value;
  const msg  = document.getElementById('editMsg');
  const f    = document.getElementById('editForm');

  if (mode === 'occurrence') {
    const parentId = parseInt(document.getElementById('editParentId').value);
    if (!f.deadline.value) {
      msg.className='msg err'; msg.textContent='Дедлайн обязателен для материализации occurrence'; return;
    }
    const body = {
      parent_id: parentId,
      deadline: new Date(f.deadline.value).toISOString(),
      title: f.title.value,
      description: f.description.value,
      status: f.status.value
    };
    const r = await fetch(API, {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
    const data = await r.json();
    r.ok ? (msg.className='msg ok', msg.textContent='Materialized', reloadCurrent())
         : (msg.className='msg err', msg.textContent=data.error||'Error');
    return;
  }

  // Only include repeatable/deadline if they were loaded from the server response.
  // Omitting them lets the backend preserve the existing schedule via load-then-merge.
  const body = { title:f.title.value, description:f.description.value, status:f.status.value };
  if (document.getElementById('editHasSchedule').value === '1') {
    body.repeatable = f.repeatable.value;
    if (f.deadline.value) body.deadline = new Date(f.deadline.value).toISOString();
  }
  const r = await fetch(API + '/' + id, {method:'PUT',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
  const data = await r.json();
  r.ok ? (msg.className='msg ok', msg.textContent='Обновлено #'+data.id, reloadCurrent())
       : (msg.className='msg err', msg.textContent=data.error||'Error');
}

async function deleteTask() {
  const id = document.getElementById('editId').value;
  if (!id || !confirm('Удалить #' + id + '?')) return;
  const msg = document.getElementById('editMsg');
  const r = await fetch(API + '/' + id, {method:'DELETE'});
  if (r.status === 204) { msg.className='msg ok'; msg.textContent='Удалено #'+id; document.getElementById('editBlock').style.display='none'; reloadCurrent(); }
  else { const d=await r.json(); msg.className='msg err'; msg.textContent=d.error||'Error'; }
}

async function quickDel(id) {
  if (!confirm('Удалить #' + id + '?')) return;
  const r = await fetch(API + '/' + id, {method:'DELETE'});
  if (r.status === 204) reloadCurrent();
}

// ── Форма создания ──────────────────────────────────────────
function onRepChange(v) {
  document.getElementById('deadlineRow').style.display  = 'block';
  const lbl   = document.getElementById('deadlineLabel');
  const hint  = document.getElementById('deadlineHint');
  if (v === 'none') {
    lbl.textContent = 'Дедлайн';
    hint.style.display = 'none';
  } else {
    lbl.textContent = 'Дата первого выполнения / время повтора *';
    hint.style.display = 'block';
  }
  document.getElementById('wdaySection').style.display  = v === 'weekly'  ? 'block' : 'none';
  document.getElementById('dailySection').style.display = v === 'daily'   ? 'block' : 'none';
  const ms = document.getElementById('monthlySection');
  ms.style.display = v === 'monthly' ? 'block' : 'none';
  if (v === 'monthly') {
    buildMdayGrid();
    showMdayGrid(false);
    const first = ms.querySelector('input[type=radio]');
    if (first) first.checked = true;
  }
}

function showMdayGrid(show) {
  document.getElementById('customMdayGrid').style.display = show ? 'block' : 'none';
  if (show) buildMdayGrid();
}

// Также скрываем сетку при переключении с custom.
document.addEventListener('DOMContentLoaded', () => {
  document.querySelectorAll('input[name=monthlyMode]').forEach(r => {
    r.addEventListener('change', () => showMdayGrid(r.value === 'custom'));
  });
});

function buildMdayGrid() {
  const grid = document.getElementById('mdayGrid');
  if (grid.children.length) return;
  for (let d = 1; d <= 31; d++) {
    const lbl = document.createElement('label');
    const cb  = document.createElement('input');
    cb.type = 'checkbox'; cb.name = 'mday'; cb.value = d;
    lbl.appendChild(cb);
    lbl.appendChild(document.createTextNode(d));
    grid.appendChild(lbl);
  }
}

async function submitCreate(e) {
  e.preventDefault();
  const f   = e.target;
  const rep = f.repeatable.value;
  const msg = document.getElementById('createMsg');
  const body = { title: f.title.value, description: f.description.value || '', status: f.status.value, repeatable: rep };

  if (rep !== 'none' && !f.deadline.value) { msg.className='msg err'; msg.textContent='Дедлайн обязателен для периодических задач'; return; }
  if (f.deadline.value) body.deadline = new Date(f.deadline.value).toISOString();

  if (rep === 'weekly') {
    const days = [];
    f.querySelectorAll('input[name=wday]:checked').forEach(cb => days.push(parseInt(cb.value)));
    if (!days.length) { msg.className='msg err'; msg.textContent='Выберите хотя бы один день недели'; return; }
    body.schedule_wday = days; // [1..7]

  } else if (rep === 'daily') {
    const mode = f.querySelector('input[name=dailyMode]:checked')?.value || 'every';
    if (mode === 'even') body.schedule_mday = EVEN_DAYS;
    else if (mode === 'odd') body.schedule_mday = ODD_DAYS;
    // 'every': schedule_mday не передается

  } else if (rep === 'monthly') {
    const mode = f.querySelector('input[name=monthlyMode]:checked')?.value || 'even';
    if (mode === 'even') {
      body.schedule_mday = EVEN_DAYS;
    } else if (mode === 'odd') {
      body.schedule_mday = ODD_DAYS;
    } else {
      const days = [];
      f.querySelectorAll('input[name=mday]:checked').forEach(cb => days.push(parseInt(cb.value)));
      if (!days.length) { msg.className='msg err'; msg.textContent='Выберите хотя бы одно число месяца'; return; }
      body.schedule_mday = days; // [1..31]
    }
  }

  try {
    const r = await fetch(API, {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)});
    const data = await r.json();
    if (r.ok) { msg.className='msg ok'; msg.textContent='Создано #'+data.id; e.target.reset(); onRepChange('none'); reloadCurrent(); }
    else { msg.className='msg err'; msg.textContent=data.error||'Error'; }
  } catch(ex) { msg.className='msg err'; msg.textContent=String(ex); }
}

// ── Вспомогательные функции ─────────────────────────────────
function showWrap(h) { document.getElementById('taskWrap').innerHTML = h; }
function fmtDate(d)  { return d.toISOString().slice(0,10); }
function fmtDt(s)    { return s ? new Date(s).toLocaleString('ru') : '—'; }
function esc(s)      { return String(s||'').replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;'); }
function sBadge(s)   { return '<span class="badge s-' + s + '">' + s + '</span>'; }
function rBadge(r)   {
  if (!r || r === 'none') return '<span style="color:#475569">разовая</span>';
  return '<span class="badge r-' + r + '">' + r + '</span>';
}

function repeatInfo(t) {
  const r = t.repeatable || 'none';
  if (r === 'none') return '<span style="color:#475569">разовая</span>';
  let detail = '';
  if (r === 'weekly') detail = wdayText(t.schedule_wday);
  else if (r === 'monthly') detail = mdayText(t.schedule_mday);
  else if (r === 'daily') detail = t.schedule_mday?.length ? 'дни: ' + mdayText(t.schedule_mday) : 'каждый день';
  return rBadge(r) + (detail ? '<br><span style="color:#94a3b8;font-size:.75em">' + esc(detail) + '</span>' : '');
}

function wdayText(days) {
  const names = {1:'Пн',2:'Вт',3:'Ср',4:'Чт',5:'Пт',6:'Сб',7:'Вс'};
  return (days || []).map(d => names[d] || d).join(', ');
}

function mdayText(days) {
  return (days || []).join(', ');
}

selectPeriod('week');
</script>
</body>
</html>`)
