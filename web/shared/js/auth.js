/**
 * 认证状态管理模块
 * 处理 JWT token 的存储、读取、删除，以及权限检查
 */

const TOKEN_KEY = 'api_gateway_token';
const USER_KEY = 'api_gateway_user';

/**
 * 获取 JWT token
 * @returns {string|null}
 */
function getToken() {
  return localStorage.getItem(TOKEN_KEY);
}

/**
 * 保存 JWT token
 * @param {string} token
 */
function setToken(token) {
  localStorage.setItem(TOKEN_KEY, token);
}

/**
 * 删除 JWT token（退出登录）
 */
function removeToken() {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
}

/**
 * 获取当前用户信息
 * @returns {object|null}
 */
function getUser() {
  const userStr = localStorage.getItem(USER_KEY);
  if (!userStr) return null;
  try {
    return JSON.parse(userStr);
  } catch {
    return null;
  }
}

/**
 * 保存用户信息
 * @param {object} user
 */
function setUser(user) {
  localStorage.setItem(USER_KEY, JSON.stringify(user));
}

/**
 * 检查是否已登录
 * @returns {boolean}
 */
function isAuthenticated() {
  return !!getToken();
}

/**
 * 检查是否是管理员
 * @returns {boolean}
 */
function isAdmin() {
  const user = getUser();
  return user && (user.role === 1 || user.is_admin === true);
}

/**
 * 如果未登录，跳转到登录页
 * @param {string} loginUrl - 登录页 URL
 */
function redirectIfNotAuth(loginUrl = '/web/user/index.html') {
  if (!isAuthenticated()) {
    window.location.href = loginUrl;
  }
}

/**
 * 如果不是管理员，跳转到用户端
 * @param {string} userUrl - 用户端 URL
 */
function redirectIfNotAdmin(userUrl = '/web/user/dashboard.html') {
  if (!isAuthenticated()) {
    window.location.href = '/web/admin/index.html';
    return;
  }
  if (!isAdmin()) {
    window.location.href = userUrl;
  }
}

/**
 * 退出登录
 * @param {string} redirectUrl - 退出后跳转的 URL
 */
function logout(redirectUrl = '/web/user/index.html') {
  removeToken();
  window.location.href = redirectUrl;
}

/**
 * 解析 JWT payload（不验证签名，仅前端展示用）
 * @param {string} token
 * @returns {object|null}
 */
function parseJWT(token) {
  try {
    const base64Url = token.split('.')[1];
    const base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/');
    const jsonPayload = decodeURIComponent(
      atob(base64)
        .split('')
        .map((c) => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
        .join('')
    );
    return JSON.parse(jsonPayload);
  } catch {
    return null;
  }
}

/**
 * 检查 token 是否即将过期
 * @param {number} thresholdSeconds - 提前多少秒提醒（默认 300 秒 = 5 分钟）
 * @returns {boolean}
 */
function isTokenExpiringSoon(thresholdSeconds = 300) {
  const token = getToken();
  if (!token) return true;

  const payload = parseJWT(token);
  if (!payload || !payload.exp) return true;

  const now = Math.floor(Date.now() / 1000);
  return payload.exp - now < thresholdSeconds;
}

// 导出（兼容非模块化脚本）
window.auth = {
  getToken,
  setToken,
  removeToken,
  getUser,
  setUser,
  isAuthenticated,
  isAdmin,
  redirectIfNotAuth,
  redirectIfNotAdmin,
  logout,
  parseJWT,
  isTokenExpiringSoon,
};
