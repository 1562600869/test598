const API = '/api/challenges';

function showToast(message, type = 'success') {
  const toast = document.createElement('div');
  toast.className = `toast ${type}`;
  toast.textContent = message;
  document.body.appendChild(toast);
  setTimeout(() => toast.remove(), 2500);
}

function switchView(viewName) {
  document.querySelectorAll('.view').forEach(v => v.classList.remove('active'));
  document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
  const view = document.getElementById('view-' + viewName);
  if (view) view.classList.add('active');
  const btn = document.querySelector(`.nav-btn[data-view="${viewName}"]`);
  if (btn) btn.classList.add('active');
}

function escapeHtml(text) {
  const div = document.createElement('div');
  div.textContent = text || '';
  return div.innerHTML;
}

async function fetchJSON(url, options = {}) {
  const res = await fetch(url, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  if (!res.ok) {
    const errText = await res.text();
    throw new Error(errText || `HTTP ${res.status}`);
  }
  return res.json();
}

function saveIdentity(challengeId, participant) {
  const identities = JSON.parse(localStorage.getItem('identities') || '{}');
  identities[challengeId] = participant;
  localStorage.setItem('identities', JSON.stringify(identities));
}

function getIdentity(challengeId) {
  const identities = JSON.parse(localStorage.getItem('identities') || '{}');
  return identities[challengeId] || null;
}

function removeIdentity(challengeId) {
  const identities = JSON.parse(localStorage.getItem('identities') || '{}');
  delete identities[challengeId];
  localStorage.setItem('identities', JSON.stringify(identities));
}

async function loadChallengeList() {
  try {
    const challenges = await fetchJSON(API);
    const listEl = document.querySelector('.challenge-list');
    const emptyEl = document.getElementById('empty-list');

    if (!challenges.length) {
      emptyEl.style.display = 'block';
      listEl.innerHTML = '';
      listEl.appendChild(emptyEl);
      return;
    }

    emptyEl.style.display = 'none';
    listEl.innerHTML = challenges.map(c => {
      const progress = c.days > 0 ? Math.min(100, (c.days_passed / c.days) * 100) : 0;
      return `
        <div class="challenge-card ${c.is_completed ? 'completed' : ''}" data-id="${c.id}">
          <div class="challenge-title">${escapeHtml(c.title)}</div>
          ${c.description ? `<div class="challenge-desc">${escapeHtml(c.description)}</div>` : ''}
          <div class="challenge-meta">
            <span>👥 ${c.participant_count} 人参与</span>
            <span>📅 ${c.days_passed}/${c.days} 天</span>
            ${c.is_completed ? '<span>✅ 已完成</span>' : ''}
          </div>
          <div class="progress-bar">
            <div class="progress-fill" style="width: ${progress}%"></div>
          </div>
        </div>
      `;
    }).join('');

    listEl.querySelectorAll('.challenge-card').forEach(card => {
      card.addEventListener('click', () => loadChallengeDetail(card.dataset.id));
    });
  } catch (err) {
    showToast('加载失败: ' + err.message, 'error');
  }
}

async function loadChallengeDetail(id) {
  try {
    const detail = await fetchJSON(`${API}/${id}`);
    const participantsData = await fetchJSON(`${API}/${id}/participants`);
    const participants = participantsData.participants;
    const daysPassed = participantsData.days_passed;

    const identity = getIdentity(id);
    let myParticipant = null;
    if (identity) {
      myParticipant = participants.find(p => p.id === identity.id);
    }

    const progress = detail.days > 0 ? Math.min(100, (detail.days_passed / detail.days) * 100) : 0;

    const detailHtml = `
      <button class="back-btn" onclick="goHome()">← 返回列表</button>
      <div class="card">
        <div class="detail-header">
          <div>
            <h2>${escapeHtml(detail.title)}</h2>
            ${detail.description ? `<p style="color:#666;margin-top:8px;">${escapeHtml(detail.description)}</p>` : ''}
          </div>
        </div>
        <div class="detail-stats">
          <div class="stat-box">
            <div class="stat-value">${detail.participant_count}</div>
            <div class="stat-label">参与人数</div>
          </div>
          <div class="stat-box">
            <div class="stat-value">${detail.today_checkin_count}</div>
            <div class="stat-label">今日打卡</div>
          </div>
          <div class="stat-box">
            <div class="stat-value">${detail.days_passed}/${detail.days}</div>
            <div class="stat-label">进度天数</div>
          </div>
          <div class="stat-box">
            <div class="stat-value">${Math.round(progress)}%</div>
            <div class="stat-label">挑战进度</div>
          </div>
        </div>
        <div class="progress-bar">
          <div class="progress-fill" style="width: ${progress}%"></div>
        </div>

        ${renderCheckinPanel(detail, myParticipant)}
      </div>

      <div class="participants-section">
        <h3>参与者排行 (${participants.length} 人)</h3>
        ${participants.length ? participants.map((p, idx) => `
          <div class="participant-item">
            <div class="participant-info">
              <span style="color:#999;width:24px;text-align:center;">${idx + 1}</span>
              <div class="participant-avatar ${p.checked_in_today ? 'checked-in' : ''}">
                ${escapeHtml(p.nickname.charAt(0).toUpperCase())}
              </div>
              <div>
                <div class="participant-name">${escapeHtml(p.nickname)}</div>
                <div style="font-size:12px;color:#999;">打卡 ${p.checkin_count}/${daysPassed} 天 · 完成率 ${p.completion_rate}%</div>
              </div>
            </div>
            <span class="checkin-badge ${p.checked_in_today ? 'done' : 'pending'}">
              ${p.checked_in_today ? '今日已打卡' : '今日未打卡'}
            </span>
          </div>
        `).join('') : '<p style="color:#999;text-align:center;padding:20px;">暂无参与者</p>'}
      </div>
    `;

    document.getElementById('detail-content').innerHTML = detailHtml;
    switchView('detail');
  } catch (err) {
    showToast('加载失败: ' + err.message, 'error');
  }
}

function renderCheckinPanel(detail, myParticipant) {
  const id = detail.id;

  if (!myParticipant) {
    return `
      <div class="checkin-panel">
        <h3>加入挑战</h3>
        <p style="color:#666;margin-bottom:12px;font-size:13px;">输入昵称加入这个挑战</p>
        <form id="join-form" class="identity-form" onsubmit="event.preventDefault(); handleJoin(${id});">
          <input type="text" id="join-nickname" placeholder="输入你的昵称" maxlength="20" required>
          <button type="submit" class="btn-primary">加入挑战</button>
        </form>
      </div>
    `;
  }

  const myCompletionRate = myParticipant.completion_rate;
  const hasCheckedIn = myParticipant.checked_in_today;

  return `
    <div class="checkin-panel">
      <h3>你好，${escapeHtml(myParticipant.nickname)}！</h3>
      <div style="display:flex;gap:16px;flex-wrap:wrap;align-items:center;">
        <div style="font-size:14px;color:#666;">
          个人完成率：<strong style="color:#1890ff;font-size:18px;">${myCompletionRate}%</strong>
          (打卡 ${myParticipant.checkin_count} 天)
        </div>
        <div style="margin-left:auto;">
          ${hasCheckedIn
            ? `<button class="btn-success" disabled>✓ 今日已打卡</button>`
            : `<button class="btn-success" onclick="handleCheckin(${id})">立即打卡</button>`
          }
        </div>
      </div>
      <div style="margin-top:12px;font-size:12px;color:#999;">
        打卡 ${myParticipant.checkin_count} / 已进行 ${detail.days_passed} 天
      </div>
    </div>
  `;
}

async function handleJoin(challengeId) {
  const nickname = document.getElementById('join-nickname').value.trim();
  if (!nickname) {
    showToast('请输入昵称', 'error');
    return;
  }

  try {
    const participant = await fetchJSON(`${API}/join`, {
      method: 'POST',
      body: JSON.stringify({ challenge_id: challengeId, nickname }),
    });
    saveIdentity(challengeId, participant);
    showToast('加入成功！');
    loadChallengeDetail(challengeId);
  } catch (err) {
    showToast(err.message, 'error');
  }
}

async function handleCheckin(challengeId) {
  const identity = getIdentity(challengeId);
  if (!identity) {
    showToast('请先加入挑战', 'error');
    return;
  }

  try {
    await fetchJSON(`${API}/checkin`, {
      method: 'POST',
      body: JSON.stringify({
        challenge_id: challengeId,
        participant_id: identity.id,
      }),
    });
    showToast('打卡成功！');
    loadChallengeDetail(challengeId);
  } catch (err) {
    showToast(err.message, 'error');
  }
}

function goHome() {
  switchView('home');
  loadChallengeList();
}

document.getElementById('create-form').addEventListener('submit', async (e) => {
  e.preventDefault();
  const form = e.target;
  const data = {
    title: form.title.value.trim(),
    description: form.description.value.trim(),
    days: parseInt(form.days.value, 10),
  };

  if (!data.title) {
    showToast('请输入标题', 'error');
    return;
  }
  if (!data.days || data.days < 1) {
    showToast('持续天数必须大于0', 'error');
    return;
  }

  try {
    const challenge = await fetchJSON(API, {
      method: 'POST',
      body: JSON.stringify(data),
    });
    showToast('挑战发起成功！');
    form.reset();
    form.days.value = 30;
    goHome();
  } catch (err) {
    showToast(err.message, 'error');
  }
});

document.querySelectorAll('.nav-btn').forEach(btn => {
  btn.addEventListener('click', () => switchView(btn.dataset.view));
});

document.addEventListener('DOMContentLoaded', () => {
  loadChallengeList();
});
