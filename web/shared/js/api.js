/**
 * API 调用封装模块
 * 自动附加 JWT token，统一错误处理
 */

const API_BASE = ''; // 相对路径，与前端同域

/**
 * 通用 Fetch 封装
 * @param {string} path - API 路径（如 /api/v1/auth/login）
 * @param {object} options - Fetch options
 * @returns {Promise<any>}
 */
async function apiFetch(path, options = {}) {
  const token = auth.getToken();

  const headers = {
    'Content-Type': 'application/json',
    ...options.headers,
  };

  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const response = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  // 401 未授权，跳转登录页
  if (response.status === 401) {
    auth.removeToken();
    const isAdmin = path.includes('/admin/') || path.includes('/Admin');
    window.location.href = isAdmin ? '/web/admin/index.html' : '/web/user/index.html';
    throw new Error('未授权，请重新登录');
  }

  // 解析 JSON
  const data = await response.json();

  if (!response.ok) {
    throw new Error(data.error || `请求失败 (${response.status})`);
  }

  return data;
}

/**
 * GET 请求
 * @param {string} path
 * @returns {Promise<any>}
 */
function apiGet(path) {
  return apiFetch(path, { method: 'GET' });
}

/**
 * POST 请求
 * @param {string} path
 * @param {object} data - 请求体 JSON
 * @returns {Promise<any>}
 */
function apiPost(path, data = {}) {
  return apiFetch(path, {
    method: 'POST',
    body: JSON.stringify(data),
  });
}

/**
 * PUT 请求
 * @param {string} path
 * @param {object} data - 请求体 JSON
 * @returns {Promise<any>}
 */
function apiPut(path, data = {}) {
  return apiFetch(path, {
    method: 'PUT',
    body: JSON.stringify(data),
  });
}

/**
 * DELETE 请求
 * @param {string} path
 * @returns {Promise<any>}
 */
function apiDelete(path) {
  return apiFetch(path, { method: 'DELETE' });
}

// 导出（兼容非模块化脚本）
window.api = {
  get: apiGet,
  post: apiPost,
  put: apiPut,
  del: apiDelete,
  fetch: apiFetch,
};
