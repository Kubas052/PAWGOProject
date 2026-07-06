const API = 'http://localhost:8080/api';

const $ = id => document.getElementById(id);
const token = () => localStorage.getItem('jwt');
const setToken = (t) => localStorage.setItem('jwt', t);
const clearToken = () => localStorage.removeItem('jwt');

function decodePayload(token) {
  try {
    const base64 = token.split('.')[1];
    return JSON.parse(atob(base64));
  } catch (e) {
    console.error('Blad dekodowania tokenu:', e);
    return null;
  }
}

function getAuthHeaders() {
  const t = token();
  return {
    'Content-Type': 'application/json',
    'Authorization': t ? `Bearer ${t}` : '',
  };
}

function showMsg(el, text, isError = false) {
  el.textContent = text;
  el.className = 'msg' + (isError ? ' error' : '');
  setTimeout(() => { el.textContent = ''; el.className = 'msg'; }, 4000);
}

async function renderBooks() {
  const list = $('bookList');
  list.innerHTML = '<p>Ladowanie...</p>';
  try {
    const res = await fetch(`${API}/books`, { headers: getAuthHeaders() });
    if (!res.ok) throw new Error('Nie udalo sie pobrac ksiazek');
    const books = await res.json();
    
    if (!books.length) {
      list.innerHTML = '<p>Brak ksiazek w bibliotece.</p>';
    } else {
      let html = '';
      const payload = token() ? decodePayload(token()) : null;
      const currentUserId = payload ? payload.user_id : null;
      const isAdmin = payload && payload.role === 'admin';
      
      for (const b of books) {
        const avg = b.avg_rating || 0;
        html += `<div class="book-item" data-id="${b.id}">
          <div class="book-info">
            <h3>${b.title}</h3>
            <div class="author">Autor: ${b.author}</div>
            ${b.description ? `<div class="desc">${b.description}</div>` : ''}
            <div class="admin-actions">
              ${isAdmin ? `<button class="btn-edit" onclick="enableEdit(${b.id})">Edytuj</button>
                          <button class="btn-delete" onclick="deleteBook(${b.id})">Usun</button>` : ''}
            </div>
            <div class="edit-form hidden" id="editForm_${b.id}">
              <input type="text" id="editTitle_${b.id}" value="${b.title}" placeholder="Tytul" />
              <input type="text" id="editAuthor_${b.id}" value="${b.author}" placeholder="Autor" />
              <input type="text" id="editDesc_${b.id}" value="${b.description || ''}" placeholder="Opis" />
              <button onclick="saveEdit(${b.id})">Zapisz</button>
              <button class="cancel" onclick="cancelEdit(${b.id})">Anuluj</button>
            </div>
          </div>
          <div class="book-meta">
            <div class="avg-rating">⭐ ${avg.toFixed(1)}</div>
            <div class="stars" data-book="${b.id}">
              ${[1,2,3,4,5].map(s => `<span data-score="${s}" onclick="rateBook(${b.id}, ${s})">★</span>`).join('')}
            </div>
            <span style="font-size:0.8rem;color:#94a3b8;">${b.Ratings ? b.Ratings.length : 0} ocen</span>
          </div>
        </div>`;
      }
      list.innerHTML = html;
      
      if (currentUserId) {
        for (const b of books) {
          const userRating = b.Ratings?.find(r => r.user_id === currentUserId);
          if (userRating) {
            const stars = document.querySelector(`.stars[data-book="${b.id}"]`);
            if (stars) {
              stars.querySelectorAll('span').forEach(el => {
                const score = parseInt(el.dataset.score);
                if (score <= userRating.score) el.classList.add('active');
              });
            }
          }
        }
      }
    }
    
    const payload = token() ? decodePayload(token()) : null;
    const isAdmin = payload && payload.role === 'admin';
    const adminSection = $('adminSection');
    if (isAdmin) {
      adminSection.classList.add('visible');
    } else {
      adminSection.classList.remove('visible');
    }
    
  } catch (err) {
    list.innerHTML = `<p class="error">Blad: ${err.message}</p>`;
  }
}

async function rateBook(bookId, score) {
  if (!token()) {
    alert('Musisz byc zalogowany, aby oceniac!');
    return;
  }
  try {
    const res = await fetch(`${API}/books/${bookId}/rate`, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify({ score }),
    });
    if (!res.ok) {
      const err = await res.json();
      throw new Error(err.error || 'Blad oceny');
    }
    renderBooks();
  } catch (err) {
    alert('Blad: ' + err.message);
  }
}

$('addBookBtn').addEventListener('click', async () => {
  const title = $('newTitle').value.trim();
  const author = $('newAuthor').value.trim();
  const desc = $('newDesc').value.trim();
  if (!title || !author) {
    showMsg($('adminMsg'), 'Tytul i autor sa wymagane!', true);
    return;
  }
  try {
    const res = await fetch(`${API}/books`, {
      method: 'POST',
      headers: getAuthHeaders(),
      body: JSON.stringify({ title, author, description: desc }),
    });
    if (!res.ok) {
      const err = await res.json();
      throw new Error(err.error || 'Nie udalo sie dodac');
    }
    $('newTitle').value = '';
    $('newAuthor').value = '';
    $('newDesc').value = '';
    showMsg($('adminMsg'), 'Ksiazka dodana!');
    renderBooks();
  } catch (err) {
    showMsg($('adminMsg'), err.message, true);
  }
});

function enableEdit(id) {
  document.getElementById(`editForm_${id}`).classList.remove('hidden');
}
function cancelEdit(id) {
  document.getElementById(`editForm_${id}`).classList.add('hidden');
}
async function saveEdit(id) {
  const title = document.getElementById(`editTitle_${id}`).value.trim();
  const author = document.getElementById(`editAuthor_${id}`).value.trim();
  const desc = document.getElementById(`editDesc_${id}`).value.trim();
  if (!title || !author) {
    alert('Tytul i autor sa wymagane!');
    return;
  }
  try {
    const res = await fetch(`${API}/books/${id}`, {
      method: 'PUT',
      headers: getAuthHeaders(),
      body: JSON.stringify({ title, author, description: desc }),
    });
    if (!res.ok) throw new Error('Blad aktualizacji');
    cancelEdit(id);
    renderBooks();
  } catch (err) {
    alert('Blad: ' + err.message);
  }
}

async function deleteBook(id) {
  if (!confirm('Czy na pewno chcesz usunac te ksiazke? (wraz z ocenami)')) return;
  try {
    const res = await fetch(`${API}/books/${id}`, {
      method: 'DELETE',
      headers: getAuthHeaders(),
    });
    if (!res.ok) throw new Error('Nie udalo sie usunac');
    renderBooks();
  } catch (err) {
    alert('Blad: ' + err.message);
  }
}

async function login() {
  const username = $('loginInput').value.trim();
  const password = $('passwordInput').value.trim();
  if (!username || !password) { alert('Wypelnij wszystkie pola'); return; }
  try {
    const res = await fetch(`${API}/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password }),
    });
    if (!res.ok) throw new Error('Bledny login lub haslo');
    const data = await res.json();
    setToken(data.token);
    updateUI();
    renderBooks();
  } catch (err) {
    alert('Blad: ' + err.message);
  }
}

async function register() {
  const username = $('loginInput').value.trim();
  const password = $('passwordInput').value.trim();
  if (!username || password.length < 6) {
    alert('Login i haslo (min. 6 znakow) sa wymagane.');
    return;
  }
  try {
    const res = await fetch(`${API}/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password }),
    });
    if (!res.ok) {
      const err = await res.json();
      throw new Error(err.error || 'Rejestracja nieudana');
    }
    alert('Rejestracja udana! Mozesz sie teraz zalogowac.');
    $('passwordInput').value = '';
  } catch (err) {
    alert('Blad: ' + err.message);
  }
}

function logout() {
  clearToken();
  updateUI();
  renderBooks();
}

function updateUI() {
  const t = token();
  const userInfo = $('userInfo');
  const loginBtn = $('loginBtn');
  const registerBtn = $('registerBtn');
  const logoutBtn = $('logoutBtn');
  const loginInput = $('loginInput');
  const passwordInput = $('passwordInput');
  
  if (t) {
    const payload = decodePayload(t);
    userInfo.textContent = `Zalogowany: ${payload?.user_id || 'User'} (${payload?.role || 'user'})`;
    loginBtn.classList.add('hidden');
    registerBtn.classList.add('hidden');
    logoutBtn.classList.remove('hidden');
    loginInput.disabled = true;
    passwordInput.disabled = true;
  } else {
    userInfo.textContent = 'Nie zalogowano';
    loginBtn.classList.remove('hidden');
    registerBtn.classList.remove('hidden');
    logoutBtn.classList.add('hidden');
    loginInput.disabled = false;
    passwordInput.disabled = false;
    loginInput.value = '';
    passwordInput.value = '';
  }
}

$('loginBtn').addEventListener('click', login);
$('registerBtn').addEventListener('click', register);
$('logoutBtn').addEventListener('click', logout);

$('passwordInput').addEventListener('keydown', (e) => {
  if (e.key === 'Enter') login();
});
$('loginInput').addEventListener('keydown', (e) => {
  if (e.key === 'Enter') login();
});

updateUI();
renderBooks();