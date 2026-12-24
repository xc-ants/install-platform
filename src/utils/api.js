// API接口定义 - 支持多环境配置
import { httpClient } from './http'

// 认证接口
export const authAPI = {
  login: (data) => httpClient.post('/login', data),
  logout: () => httpClient.post('/logout'),
  checkAuth: () => httpClient.get('/auth/check')
}

// 项目管理接口
export const projectsAPI = {
  getProjects: () => httpClient.get('/projects'),
  createProject: (data) => httpClient.post('/projects', data),
  updateProject: (id, data) => httpClient.put(`/projects/${id}`, data),
  deleteProject: (id) => httpClient.delete(`/projects/${id}`),
  getProject: (id) => httpClient.get(`/projects/${id}`),
  getProjectServices: (id) => httpClient.get(`/projects/${id}/services`),
  getRemoteProjectsYAMLParsed: (name, serverId) => httpClient.get(`/projects/${name}/remote-yaml/parsed${serverId ? `?server_id=${encodeURIComponent(serverId)}` : ''}`),
  updateRemoteYAML: (name, content, serverId) => httpClient.put(`/projects/${name}/remote-yaml`, { content, ...(serverId ? { server_id: serverId } : {}) }),
  updateProjectCode: (name, serverId) => httpClient.post(`/projects/${name}/update-code`, { server_id: serverId }),
  getGitRefs: (projectName, repoUrl, serverId) => httpClient.get(`/projects/${projectName}/git-refs?repo=${encodeURIComponent(repoUrl)}${serverId ? `&server_id=${encodeURIComponent(serverId)}` : ''}`)
}

// 构建管理接口
export const buildAPI = {
  getBuildHistory: (projectName) => httpClient.get(`/build/history/${projectName}`),
  deleteBuildHistory: (buildId) => httpClient.delete(`/build/history/${buildId}`),
  startBuild: (data) => httpClient.post('/build/start', data),
  cancelBuild: (buildId) => httpClient.post('/build/cancel', { build_id: buildId }),
  rebuild: (buildId) => httpClient.post('/build/rebuild', { build_id: buildId }),
  getBuildStatus: (buildId) => httpClient.get(`/build/status/${buildId}`),
  getBuildLog: (buildId) => httpClient.get(`/build/log/${buildId}`),
  downloadBuild: (tag, branch) => httpClient.post('/build/download', { tag, branch })
}

// 版本管理接口
export const releasesAPI = {
  getReleases: () => httpClient.get('/releases'),
  createRelease: (data) => httpClient.post('/releases', data),
  updateRelease: (id, data) => httpClient.put(`/releases/${id}`, data),
  deleteRelease: (id) => httpClient.delete(`/releases/${id}`),
  getRelease: (id) => httpClient.get(`/releases/${id}`),
  downloadRelease: (id) => httpClient.get(`/releases/${id}/download`),
  // 代理请求获取远程版本列表
  proxyReleases: (url) => httpClient.get(`/releases/proxy?url=${encodeURIComponent(url)}`),
  createManagedRelease: (data) => httpClient.post('/releases/manage/item', data),
  updateManagedRelease: (data) => httpClient.put('/releases/manage/item', data),
  deleteManagedRelease: (data) => httpClient.delete('/releases/manage/item', { data })
}

// 服务器管理接口
export const serversAPI = {
  getServers: () => httpClient.get('/servers'),
  getLoginHelper: (id) => httpClient.get(`/servers/${id}/login-helper`),
  addServer: (data) => httpClient.post('/servers', data),
  updateServer: (id, data) => httpClient.put(`/servers/${id}`, data),
  deleteServer: (id) => httpClient.delete(`/servers/${id}`),
  getServer: (id) => httpClient.get(`/servers/${id}`),
  testConnection: (id) => httpClient.post(`/servers/${id}/test`),
  getServerStatus: (id) => httpClient.get(`/servers/${id}/status`)
}

// 环境管理接口
export const environmentsAPI = {
  getEnvironments: () => httpClient.get('/environments'),
  createEnvironment: (data) => httpClient.post('/environments', data),
  updateEnvironment: (id, data) => httpClient.put(`/environments/${id}`, data),
  deleteEnvironment: (id) => httpClient.delete(`/environments/${id}`),
  getEnvironment: (id) => httpClient.get(`/environments/${id}`),
  testEnvironment: (id) => httpClient.post(`/environments/${id}/test`)
}

// 用户管理接口
export const usersAPI = {
  getUsers: () => httpClient.get('/users'),
  createUser: (data) => httpClient.post('/users', data),
  updateUser: (id, data) => httpClient.put(`/users/${id}`, data),
  deleteUser: (id) => httpClient.delete(`/users/${id}`),
  getUser: (id) => httpClient.get(`/users/${id}`),
  getCurrentUser: () => httpClient.get('/user/current'),
  getRoles: () => httpClient.get('/user/roles'),
  resetUserPassword: (id, newPassword) => httpClient.put(`/users/${id}`, { password: newPassword }),
  updateUserStatus: (id, status) => httpClient.put(`/users/${id}`, { status }),
  updateUserRole: (id, role) => httpClient.put(`/users/${id}`, { role })
}

// 系统管理接口
export const systemAPI = {
  getSystemInfo: () => httpClient.get('/system/info'),
  getSystemStats: () => httpClient.get('/system/stats'),
  updateSystemConfig: (config) => httpClient.put('/system/config', config),
  getSystemLogs: () => httpClient.get('/system/logs'),
  clearSystemLogs: () => httpClient.delete('/system/logs'),
  exportData: () => httpClient.get('/system/export'),
  backupData: () => httpClient.post('/system/backup'),
  restoreData: (data) => httpClient.post('/system/restore', data),
  healthCheck: () => httpClient.get('/system/health'),
  restartSystem: () => httpClient.post('/system/restart')
}

// 模板管理接口
export const templatesAPI = {
  getTemplates: () => httpClient.get('/templates'),
  createTemplate: (data) => httpClient.post('/templates', data),
  updateTemplate: (id, data) => httpClient.put(`/templates/${id}`, data),
  deleteTemplate: (id) => httpClient.delete(`/templates/${id}`),
  getTemplate: (id) => httpClient.get(`/templates/${id}`),
  useTemplate: (id, projectData) => httpClient.post(`/templates/${id}/use`, projectData)
}

// 安装管理接口
export const installAPI = {
  getHistory: (limit = 20) => httpClient.get(`/install/history?limit=${limit}`),
  generateCmd: (project, environment, server, version) => 
    httpClient.get(`/install/generate-cmd?project=${encodeURIComponent(project)}&environment=${encodeURIComponent(environment)}&server=${encodeURIComponent(server)}&version=${encodeURIComponent(version)}`),
  startInstall: (data) => httpClient.post('/install/start', data),
  cancelInstall: (installId) => httpClient.post('/install/cancel-remote', { install_id: installId }),
  getStatus: (installId) => httpClient.get(`/install/status/${installId}`),
  getLog: (installId) => httpClient.get(`/install/log/${installId}`)
}

// 导出所有API
export default {
  authAPI,
  projectsAPI,
  buildAPI,
  releasesAPI,
  serversAPI,
  environmentsAPI,
  usersAPI,
  systemAPI,
  templatesAPI,
  installAPI
}
