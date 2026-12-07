// API配置
const API_BASE_URL = 'http://localhost:8000/api';

// DOM元素
let currentUser = null;
let currentPage = 'dashboard';

// 主题相关函数
function getCurrentTheme() {
    return localStorage.getItem('theme') || 'light';
}

// 根据主题模式获取图表样式配置
function getChartThemeConfig() {
    const theme = getCurrentTheme();
    if (theme === 'dark') {
        return {
            ticksColor: '#E5E7EB',
            gridColor: 'rgba(255, 255, 255, 0.15)',
            borderColor: 'rgba(255, 255, 255, 0.3)',
            legendColor: '#E5E7EB'
        };
    } else {
        return {
            ticksColor: '#374151', // 深色字体，在浅色背景上更清晰
            gridColor: 'rgba(0, 0, 0, 0.1)', // 深色网格线
            borderColor: 'rgba(0, 0, 0, 0.2)', // 深色边框
            legendColor: '#374151' // 深色图例文字
        };
    }
}

// 认证
class Auth {
    static getToken() {
        return localStorage.getItem('gym_token');
    }

    static setToken(token) {
        localStorage.setItem('gym_token', token);
    }

    static removeToken() {
        localStorage.removeItem('gym_token');
    }

    static isAuthenticated() {
        return !!this.getToken();
    }

    static getUser() {
        const userStr = localStorage.getItem('gym_user');
        return userStr ? JSON.parse(userStr) : null;
    }

    static setUser(user) {
        localStorage.setItem('gym_user', JSON.stringify(user));
        currentUser = user;
    }

    static removeUser() {
        localStorage.removeItem('gym_user');
        currentUser = null;
    }

    static logout() {
        this.removeToken();
        this.removeUser();
        // 清除训练状态，避免切换用户后显示旧用户的训练内容
        localStorage.removeItem('trainingState');
        window.location.href = '/html/login.html';
    }
}

// API请求辅助类
class API {
    static async request(endpoint, method = 'GET', data = null) {
        const url = `${API_BASE_URL}${endpoint}`;
        const headers = {
            'Content-Type': 'application/json',
        };

        // 如果存在token，添加Authorization头
        const token = Auth.getToken();
        if (token) {
            headers['Authorization'] = `Bearer ${token}`;
        }

        const options = {
            method,
            headers,
        };

        if (data) {
            options.body = JSON.stringify(data);
        }

        try {
            const response = await fetch(url, options);
            
            // 检查响应状态
            if (!response.ok) {
                try {
                    // 尝试解析错误响应
                    const errorData = await response.json();
                    const errorMessage = errorData.error || errorData.message || `请求失败: ${response.status} ${response.statusText}`;
                    const error = new Error(errorMessage);
                    error.status = response.status;
                    error.statusText = response.statusText;
                    error.data = errorData;
                    error.url = url;
                    throw error;
                } catch (parseError) {
                    // 解析错误，直接使用HTTP状态作为错误信息
                    const error = new Error(`请求失败: ${response.status} ${response.statusText}`);
                    error.status = response.status;
                    error.statusText = response.statusText;
                    error.url = url;
                    throw error;
                }
            }

            // 解析成功响应
            try {
                const responseData = await response.json();
                return responseData;
            } catch (parseError) {
                // 解析成功响应失败（可能是空响应）
                if (response.status === 204) {
                    // 204 No Content
                    return {};
                }
                throw new Error('无法解析响应数据');
            }
        } catch (error) {
            console.error('API错误:', error);
            // 使用错误处理类处理错误
            ErrorHandler.handleAPIError(error);
            throw error;
        }
    }

    // 认证相关接口
    static async login(username, password) {
        return this.request('/login', 'POST', { username, password });
    }

    static async register(username, email, password) {
        return this.request('/register', 'POST', { username, email, password });
    }

    // 用户相关接口
    static async getProfile() {
        return this.request('/profile');
    }

    static async updateProfile(data) {
        return this.request('/profile', 'PUT', data);
    }

    // 动作相关接口
    static async getExercises() {
        return this.request('/exercises');
    }

    static async getExerciseByID(id) {
        return this.request(`/exercises/${id}`);
    }

    static async getCustomExercises() {
        return this.request('/exercises/custom');
    }

    static async createExercise(data) {
        return this.request('/exercises', 'POST', data);
    }

    static async updateExercise(id, data) {
        return this.request(`/exercises/${id}`, 'PUT', data);
    }

    static async deleteExercise(id) {
        return this.request(`/exercises/${id}`, 'DELETE');
    }

    // 训练相关接口
    static async getWorkouts() {
        return this.request('/workouts');
    }

    static async getWorkoutByID(id) {
        return this.request(`/workouts/${id}`);
    }

    static async createWorkout(data) {
        return this.request('/workouts', 'POST', data);
    }

    static async updateWorkout(id, data) {
        return this.request(`/workouts/${id}`, 'PUT', data);
    }

    static async deleteWorkout(id) {
        return this.request(`/workouts/${id}`, 'DELETE');
    }

    // 训练模板相关接口
    static async getWorkoutTemplates() {
        return this.request('/workout-templates');
    }

    static async getWorkoutTemplateByID(id) {
        return this.request(`/workout-templates/${id}`);
    }

    static async createWorkoutTemplate(data) {
        return this.request('/workout-templates', 'POST', data);
    }

    static async updateWorkoutTemplate(id, data) {
        return this.request(`/workout-templates/${id}`, 'PUT', data);
    }

    static async deleteWorkoutTemplate(id) {
        return this.request(`/workout-templates/${id}`, 'DELETE');
    }

    // 主要计划相关接口
    static async createMainPlan(data) {
        return this.request('/plans/main', 'POST', data);
    }

    static async getMainPlan() {
        return this.request('/plans/main');
    }

    static async updateMainPlan(data) {
        return this.request('/plans/main', 'PUT', data);
    }

    static async deleteMainPlan() {
        return this.request('/plans/main', 'DELETE');
    }

    // 具体计划相关接口
    static async createSpecificPlan(data) {
        return this.request('/plans/specific', 'POST', data);
    }

    static async getSpecificPlan() {
        return this.request('/plans/specific');
    }

    static async updateSpecificPlan(data) {
        return this.request('/plans/specific', 'PUT', data);
    }

    static async deleteSpecificPlan() {
        return this.request('/plans/specific', 'DELETE');
    }

    // 智能推荐相关接口
    static async getRecommendations() {
        return this.request('/recommendations');
    }

    static async createInitialTemplates() {
        return this.request('/recommendations/initial-templates', 'POST', {});
    }

    // 数据分析相关接口
    static async getBodyMetrics() {
        return this.request('/body-metrics');
    }

    static async getBodyMetric(id) {
        return this.request(`/body-metrics/${id}`);
    }

    static async createBodyMetric(data) {
        return this.request('/body-metrics', 'POST', data);
    }

    static async updateBodyMetric(id, data) {
        return this.request(`/body-metrics/${id}`, 'PUT', data);
    }

    static async deleteBodyMetric(id) {
        return this.request(`/body-metrics/${id}`, 'DELETE');
    }

    static async getStrengthProgress() {
        return this.request('/progress/strength');
    }

    static async getTrainingFrequency() {
        return this.request('/progress/frequency');
    }

    static async getAchievements() {
        return this.request('/achievements');
    }

    static async getPersonalBests() {
        return this.request('/personal-bests');
    }
}

// 错误处理类
class ErrorHandler {
    // 显示错误消息
    static showError(message, type = 'error') {
        // 创建错误消息元素
        const errorElement = document.createElement('div');
        errorElement.className = `error-message ${type}`;
        errorElement.textContent = message;
        errorElement.style.cssText = `
            position: fixed;
            top: 20px;
            right: 20px;
            padding: 15px 20px;
            border-radius: 4px;
            color: white;
            font-weight: bold;
            z-index: 10000;
            box-shadow: 0 2px 10px rgba(0, 0, 0, 0.2);
            animation: slideIn 0.3s ease-out;
        `;

        // 根据类型设置背景色
        switch (type) {
            case 'success':
                errorElement.style.backgroundColor = '#4caf50';
                break;
            case 'warning':
                errorElement.style.backgroundColor = '#ff9800';
                break;
            case 'error':
            default:
                errorElement.style.backgroundColor = '#f44336';
        }

        // 添加到页面
        document.body.appendChild(errorElement);

        // 3秒后自动移除
        setTimeout(() => {
            errorElement.style.animation = 'slideOut 0.3s ease-in';
            setTimeout(() => {
                if (errorElement.parentNode) {
                    errorElement.parentNode.removeChild(errorElement);
                }
            }, 300);
        }, 3000);
    }

    // 处理API错误
    static handleAPIError(error) {
        console.error('API错误:', error);
        
        // 解析错误消息
        let errorMessage = '操作失败，请稍后再试';
        
        if (error.message) {
            errorMessage = error.message;
        } else if (error.error) {
            errorMessage = error.error;
        }
        
        // 检查是否是计划相关的404错误
        const isPlanNotFoundError = error.message === '计划不存在' || 
                                   (error.status === 404 && 
                                    (error.url && (error.url.includes('/plans/main') || error.url.includes('/plans/specific'))));
        
        // 如果是计划相关的404错误，不显示错误消息
        if (isPlanNotFoundError) {
            console.log('计划不存在，显示空状态');
            return errorMessage;
        }
        
        // 特殊错误处理
        if (errorMessage.includes('401') || errorMessage.includes('未授权')) {
            errorMessage = '登录已过期，请重新登录';
            setTimeout(() => {
                Auth.logout();
            }, 1000);
        } else if (errorMessage.includes('403') || errorMessage.includes('禁止访问')) {
            errorMessage = '无权限执行此操作';
        } else if (errorMessage.includes('404') || errorMessage.includes('未找到')) {
            errorMessage = '请求的资源不存在';
        } else if (errorMessage.includes('500') || errorMessage.includes('服务器错误')) {
            errorMessage = '服务器内部错误，请稍后再试';
        }
        
        // 显示错误消息
        this.showError(errorMessage, 'error');
        return errorMessage;
    }

    // 处理表单验证错误
    static handleValidationError(field, message) {
        const errorElement = document.getElementById(`${field}-error`);
        if (errorElement) {
            errorElement.textContent = message;
            errorElement.style.display = 'block';
        }
        return message;
    }

    // 清除表单验证错误
    static clearValidationErrors() {
        document.querySelectorAll('.error-message').forEach(element => {
            element.style.display = 'none';
        });
    }

    // 全局错误捕获
    static setupGlobalErrorHandler() {
        // 捕获未处理的Promise错误
        window.addEventListener('unhandledrejection', (event) => {
            console.error('未处理的Promise错误:', event.reason);
            this.handleAPIError(event.reason);
        });

        // 捕获全局错误
        window.addEventListener('error', (event) => {
            console.error('全局错误:', event.error);
            this.showError('发生未知错误，请刷新页面重试', 'error');
        });
    }
}

// 表单验证工具类
class Validator {
    // 验证必填字段
    static required(value, fieldName) {
        if (!value || value.trim() === '') {
            return `${fieldName}不能为空`;
        }
        return null;
    }

    // 验证电子邮件
    static email(value) {
        const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
        if (!emailRegex.test(value)) {
            return '请输入有效的电子邮件地址';
        }
        return null;
    }

    // 验证密码强度
    static password(value) {
        if (value.length < 6) {
            return '密码长度至少为6个字符';
        }
        return null;
    }

    // 验证数字范围
    static numberRange(value, min, max, fieldName) {
        const num = parseFloat(value);
        if (isNaN(num)) {
            return `${fieldName}必须是数字`;
        }
        if (num < min) {
            return `${fieldName}不能小于${min}`;
        }
        if (num > max) {
            return `${fieldName}不能大于${max}`;
        }
        return null;
    }

    // 验证表单
    static validateForm(formData, rules) {
        const errors = {};
        let isValid = true;

        for (const [field, value] of Object.entries(formData)) {
            if (rules[field]) {
                for (const rule of rules[field]) {
                    const error = rule(value);
                    if (error) {
                        errors[field] = error;
                        isValid = false;
                        break;
                    }
                }
            }
        }

        return { isValid, errors };
    }
}

// 性能优化工具类
class PerformanceUtils {
    // 防抖函数
    static debounce(func, wait) {
        let timeout;
        return function executedFunction(...args) {
            const later = () => {
                clearTimeout(timeout);
                func(...args);
            };
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
        };
    }

    // 节流函数
    static throttle(func, limit) {
        let inThrottle;
        return function executedFunction(...args) {
            if (!inThrottle) {
                func.apply(this, args);
                inThrottle = true;
                setTimeout(() => inThrottle = false, limit);
            }
        };
    }

    // 图片懒加载
    static setupLazyLoading() {
        if ('IntersectionObserver' in window) {
            const imageObserver = new IntersectionObserver((entries, observer) => {
                entries.forEach(entry => {
                    if (entry.isIntersecting) {
                        const image = entry.target;
                        image.src = image.dataset.src;
                        imageObserver.unobserve(image);
                    }
                });
            });

            document.querySelectorAll('img[data-src]').forEach(img => {
                imageObserver.observe(img);
            });
        }
    }
}

// UI辅助函数
class UI {
    static showError(elementId, message) {
        const errorElement = document.getElementById(elementId);
        if (errorElement) {
            errorElement.textContent = message;
            errorElement.style.display = 'block';
        }
    }

    static hideError(elementId) {
        const errorElement = document.getElementById(elementId);
        if (errorElement) {
            errorElement.style.display = 'none';
        }
    }

    static showLoading(elementId) {
        const element = document.getElementById(elementId);
        if (element) {
            element.innerHTML = '<div class="loading">加载中...</div>';
        }
    }

    static hideLoading(elementId) {
        const element = document.getElementById(elementId);
        if (element) {
            element.innerHTML = '';
        }
    }

    static updateActiveNav(page) {
        // 移除所有导航链接的active类
        document.querySelectorAll('.nav-link').forEach(link => {
            link.classList.remove('active');
        });

        // 为当前页面链接添加active类
        const currentLink = document.querySelector(`[data-page="${page}"]`);
        if (currentLink) {
            currentLink.classList.add('active');
        }

        currentPage = page;
    }

    static showContent(page) {
        // 隐藏所有内容区域
        document.querySelectorAll('.content-section').forEach(section => {
            section.style.display = 'none';
        });

        // 显示当前内容区域
        const currentSection = document.getElementById(`${page}-section`);
        if (currentSection) {
            currentSection.style.display = 'block';
        }

        // 更新页面标题
        const titles = {
            dashboard: '仪表盘',
            workouts: '训练历史',
            'create-workout': '创建训练',
            'workout-detail': '训练详情',
            exercises: '动作库',
            'custom-exercises': '自定义动作管理',
            'workout-templates': '训练模板管理',
            'body-metrics': '身体指标记录',
            analytics: '数据分析',
            profile: '个人设置'
        };

        const pageTitle = document.getElementById('page-title');
        if (pageTitle) {
            pageTitle.textContent = titles[page] || '健身管理系统';
        }
    }

    static updateUserInfo() {
        const user = Auth.getUser();
        const userInfo = document.getElementById('user-info');
        if (userInfo && user) {
            userInfo.innerHTML = `
                <span>欢迎, ${user.username}</span>
                <button class="logout-btn" onclick="Auth.logout()">退出登录</button>
            `;
        }
    }
}

// 页面初始化
function initApp() {
    console.log('=== initApp 函数开始执行 ===');
    
    // 设置全局错误处理
    ErrorHandler.setupGlobalErrorHandler();
    
    // 设置性能优化
    PerformanceUtils.setupLazyLoading();
    
    // 检查认证状态
    const isAuth = Auth.isAuthenticated();
    console.log('用户是否已认证:', isAuth);
    if (!isAuth) {
        console.log('用户未认证，跳转到登录页面');
        window.location.href = '/html/login.html';
        return;
    }

    // 加载用户数据
    console.log('开始加载用户数据');
    loadUserProfile().then(() => {
        console.log('用户数据加载完成');
        // 更新用户信息
        console.log('开始更新用户信息');
        UI.updateUserInfo();
        console.log('用户信息更新完成');
        
        // 检查是否有正在进行的训练，如果有，显示悬浮窗
        checkTrainingStateAndShowFloatingWindow();
    }).catch(error => {
        console.error('加载用户数据失败:', error);
        // 使用错误处理类处理错误
        ErrorHandler.handleAPIError(error);
        Auth.logout();
    });
    console.log('=== initApp 函数执行结束 ===');
}

async function loadUserProfile() {
    try {
        const response = await API.getProfile();
        Auth.setUser(response.user);
        UI.updateUserInfo();
    } catch (error) {
        console.error('加载用户资料失败:', error);
        // 错误已经由API.request方法处理，这里只需要处理登出逻辑
        Auth.logout();
    }
}

async function loadPage(page) {
    // 调用UI类的静态方法
    UI.updateActiveNav(page);
    UI.showContent(page);

    // 加载页面特定数据
    switch (page) {
        case 'dashboard':
            await loadDashboard();
            break;
        case 'workouts':
            await loadWorkouts();
            break;

        case 'exercises':
            await loadExercises();
            break;
        case 'custom-exercises':
            await loadCustomExercises();
            break;
        case 'workout-templates':
            await loadWorkoutTemplates();
            break;
        case 'body-metrics':
            await loadBodyMetrics();
            break;
        case 'analytics':
            await loadAnalytics();
            break;
    }
}

// 自定义动作管理函数
async function loadCustomExercises() {
    const container = document.getElementById('custom-exercises-list');
    UI.showLoading('custom-exercises-list');

    try {
        const response = await API.getCustomExercises();
        const exercises = response.exercises || [];

        if (exercises.length === 0) {
            container.innerHTML = '<div class="empty-state"><h3>还没有自定义动作</h3><p>创建你的第一个自定义动作吧！</p></div>';
            return;
        }

        container.innerHTML = `
            <table class="data-table">
                <thead>
                    <tr>
                        <th>名称</th>
                        <th>分类</th>
                        <th>肌肉群</th>
                        <th>难度</th>
                        <th>操作</th>
                    </tr>
                </thead>
                <tbody>
                    ${exercises.map(exercise => `
                        <tr>
                            <td>${exercise.name}</td>
                            <td>${exercise.category}</td>
                            <td>${exercise.muscle_group}</td>
                            <td>${exercise.difficulty}</td>
                            <td>
                                <button class="btn btn-sm" onclick="editCustomExercise(${exercise.id})">编辑</button>
                                <button class="btn btn-sm" style="background-color: #e74c3c;" onclick="deleteCustomExercise(${exercise.id})">删除</button>
                            </td>
                        </tr>
                    `).join('')}
                </tbody>
            </table>
        `;
    } catch (error) {
        container.innerHTML = '<div class="empty-state"><h3>加载自定义动作失败</h3><p>请稍后再试。</p></div>';
        console.error('加载自定义动作失败:', error);
    }
}

async function deleteCustomExercise(id) {
    if (confirm('确定要删除这个自定义动作吗？')) {
        try {
            await API.deleteExercise(id);
            ErrorHandler.showError('自定义动作已删除', 'success');
            setTimeout(() => {
                loadExercises();
            }, 1000);
        } catch (error) {
            console.error('删除自定义动作失败:', error);
            // 错误已经由API.request方法处理
        }
    }
}

// 训练模板管理函数
function showCreateWorkoutTemplateForm() {
    const form = document.getElementById('create-workout-template-form');
    if (form) {
        form.style.display = 'block';
    }
}

function hideCreateWorkoutTemplateForm() {
    const form = document.getElementById('create-workout-template-form');
    if (form) {
        form.style.display = 'none';
        // 重置表单
        form.reset();
        document.getElementById('template-exercises-list').innerHTML = '';
    }
}

function addTemplateExercise() {
    const container = document.getElementById('template-exercises-list');
    const exerciseCount = container.children.length;
    
    container.innerHTML += `
        <div class="template-exercise-item" data-index="${exerciseCount}">
            <div class="form-row">
                <div class="form-group">
                    <label>动作名称</label>
                    <input type="text" name="exercise-name" placeholder="例如：哑铃飞鸟">
                </div>
                <div class="form-group">
                    <label>目标次数</label>
                    <input type="number" name="exercise-reps" placeholder="12">
                </div>
                <div class="form-group">
                    <label>组数</label>
                    <input type="number" name="exercise-sets" placeholder="4">
                </div>
                <div class="form-group">
                    <label>休息时间 (秒)</label>
                    <input type="number" name="exercise-rest" placeholder="60">
                </div>
                <button class="btn btn-sm" style="background-color: #e74c3c; margin-top: 25px;" onclick="removeTemplateExercise(${exerciseCount})">删除</button>
            </div>
        </div>
    `;
}

function removeTemplateExercise(index) {
    const container = document.getElementById('template-exercises-list');
    const item = container.querySelector(`[data-index="${index}"]`);
    if (item) {
        item.remove();
        // 更新剩余项目的索引
        updateTemplateExerciseIndices();
    }
}

function updateTemplateExerciseIndices() {
    const container = document.getElementById('template-exercises-list');
    const items = container.querySelectorAll('.template-exercise-item');
    items.forEach((item, index) => {
        item.setAttribute('data-index', index);
        const deleteBtn = item.querySelector('button');
        if (deleteBtn) {
            deleteBtn.onclick = () => removeTemplateExercise(index);
        }
    });
}

async function saveWorkoutTemplate() {
    // 清除之前的错误信息
    ErrorHandler.clearValidationErrors();
    
    // 获取表单数据
    const name = document.getElementById('template-name').value;
    const description = document.getElementById('template-description').value;
    
    // 验证表单数据
    const formData = {
        name: name.trim(),
        description: description.trim()
    };
    
    const rules = {
        name: [
            (value) => Validator.required(value, '模板名称')
        ]
    };
    
    // 执行验证
    const validation = Validator.validateForm(formData, rules);
    if (!validation.isValid) {
        // 显示验证错误
        for (const [field, error] of Object.entries(validation.errors)) {
            ErrorHandler.handleValidationError(field, error);
        }
        return;
    }
    
    // 获取模板动作列表
    const exerciseItems = document.querySelectorAll('.template-exercise-item');
    const exercises = [];
    
    for (const item of exerciseItems) {
        const nameInput = item.querySelector('input[name="exercise-name"]');
        const repsInput = item.querySelector('input[name="exercise-reps"]');
        const setsInput = item.querySelector('input[name="exercise-sets"]');
        const restInput = item.querySelector('input[name="exercise-rest"]');
        
        if (nameInput.value.trim()) {
            exercises.push({
                name: nameInput.value.trim(),
                target_reps: parseInt(repsInput.value) || 0,
                set_number: parseInt(setsInput.value) || 1,
                rest_time: parseInt(restInput.value) || 0
            });
        }
    }
    
    if (exercises.length === 0) {
        ErrorHandler.showError('请至少添加一个动作', 'warning');
        return;
    }
    
    try {
        await API.createWorkoutTemplate({
            name: formData.name,
            description: formData.description,
            details: exercises
        });
        
        // 显示成功消息
        ErrorHandler.showError('训练模板创建成功', 'success');
        
        // 隐藏表单并重新加载模板列表
        setTimeout(() => {
            hideCreateWorkoutTemplateForm();
            loadWorkoutTemplates();
        }, 1000);
    } catch (error) {
        // 错误已经由API.request方法处理
        console.error('创建训练模板失败:', error);
    }
}

async function loadWorkoutTemplates() {
    const container = document.getElementById('workout-templates-list');
    UI.showLoading('workout-templates-list');
    
    try {
        const response = await API.getWorkoutTemplates();
        const templates = response.templates || [];
        
        if (templates.length === 0) {
            container.innerHTML = '<div class="empty-state"><h3>还没有训练模板</h3><p>创建你的第一个训练模板吧！</p></div>';
            return;
        }
        
        container.innerHTML = `
            <table class="data-table">
                <thead>
                    <tr>
                        <th>名称</th>
                        <th>描述</th>
                        <th>动作数量</th>
                        <th>创建时间</th>
                        <th>操作</th>
                    </tr>
                </thead>
                <tbody>
                    ${templates.map(template => `
                        <tr>
                            <td>${template.name}</td>
                            <td>${template.description || '无描述'}</td>
                            <td>${template.details ? template.details.length : 0}</td>
                            <td>${new Date(template.created_at).toLocaleDateString()}</td>
                            <td>
                                <button class="btn btn-sm" onclick="viewWorkoutTemplate(${template.id})">查看</button>
                                <button class="btn btn-sm btn-secondary" onclick="editWorkoutTemplate(${template.id})">编辑</button>
                                <button class="btn btn-sm" style="background-color: #e74c3c;" onclick="deleteWorkoutTemplate(${template.id})">删除</button>
                                <button class="btn btn-sm btn-secondary" onclick="useWorkoutTemplate(${template.id})">使用模板</button>
                            </td>
                        </tr>
                    `).join('')}
                </tbody>
            </table>
        `;
    } catch (error) {
        container.innerHTML = '<div class="empty-state"><h3>加载训练模板失败</h3><p>请稍后再试。</p></div>';
        console.error('加载训练模板失败:', error);
    }
}

function viewWorkoutTemplate(id) {
    console.log('查看训练模板:', id);
    // 实现查看训练模板逻辑
}

function editWorkoutTemplate(id) {
    console.log('编辑训练模板:', id);
    // 实现编辑训练模板逻辑
}

async function deleteWorkoutTemplate(id) {
    if (confirm('确定要删除这个训练模板吗？')) {
        try {
            await API.deleteWorkoutTemplate(id);
            ErrorHandler.showError('训练模板已删除', 'success');
            setTimeout(() => {
                loadWorkoutTemplates();
            }, 1000);
        } catch (error) {
            console.error('删除训练模板失败:', error);
            // 错误已经由API.request方法处理
        }
    }
}

function useWorkoutTemplate(id) {
    console.log('使用训练模板:', id);
    // 实现使用训练模板创建训练的逻辑
    alert('使用模板功能开发中');
}

// 身体指标记录函数已移至 body-metrics.html 文件中

async function loadBodyMetrics() {
    const container = document.getElementById('body-metrics-history');
    UI.showLoading('body-metrics-history');

    try {
        const response = await API.getBodyMetrics();
        const metrics = response.metrics || [];

        if (metrics.length === 0) {
            container.innerHTML = '<div class="empty-state"><h3>还没有身体指标记录</h3><p>记录你的第一个身体指标数据吧！</p></div>';
            return;
        }

        // 按日期倒序排序
        metrics.sort((a, b) => new Date(b.recorded_at) - new Date(a.recorded_at));

        container.innerHTML = `
            <table class="data-table">
                <thead>
                    <tr>
                        <th>记录日期</th>
                        <th>体重 (kg)</th>
                        <th>胸围 (cm)</th>
                        <th>腰围 (cm)</th>
                        <th>臀围 (cm)</th>
                        <th>左上臂 (cm)</th>
                        <th>右上臂 (cm)</th>
                        <th>左大腿 (cm)</th>
                        <th>右大腿 (cm)</th>
                    </tr>
                </thead>
                <tbody>
                    ${metrics.map(metric => `
                        <tr>
                            <td>${new Date(metric.recorded_at).toLocaleDateString()}</td>
                            <td>${metric.weight.toFixed(1)}</td>
                            <td>${metric.measurements.chest.toFixed(1)}</td>
                            <td>${metric.measurements.waist.toFixed(1)}</td>
                            <td>${metric.measurements.hips.toFixed(1)}</td>
                            <td>${metric.measurements.left_arm.toFixed(1)}</td>
                            <td>${metric.measurements.right_arm.toFixed(1)}</td>
                            <td>${metric.measurements.left_thigh.toFixed(1)}</td>
                            <td>${metric.measurements.right_thigh.toFixed(1)}</td>
                        </tr>
                    `).join('')}
                </tbody>
            </table>
        `;
    } catch (error) {
        container.innerHTML = '<div class="empty-state"><h3>加载身体指标记录失败</h3><p>请稍后再试。</p></div>';
        console.error('加载身体指标记录失败:', error);
    }
}

// 仪表盘函数
async function loadDashboard() {
    const container = document.getElementById('dashboard-content');
    UI.showLoading('dashboard-content');

    try {
        // 并行获取所有数据
        const [achievements, personalBests, bodyMetrics, workouts] = await Promise.all([
            API.getAchievements(),
            API.getPersonalBests(),
            API.getBodyMetrics(),
            API.getWorkouts()
        ]);

        // 处理成就数据，确保即使没有记录也能正常显示
        const achievementsData = achievements?.achievements || {};
        const totalWorkouts = achievementsData?.total_workouts || 0;
        const totalDuration = achievementsData?.total_volume || 0;
        const avgDuration = totalWorkouts > 0 ? (totalDuration / totalWorkouts).toFixed(1) : 0;
        const consecutiveDays = achievementsData?.consecutive_days || 0;
        const longestStreak = achievementsData?.longest_streak || 0;
        
        // 计算当前月训练时长
        const now = new Date();
        const currentMonth = now.getMonth();
        const currentYear = now.getFullYear();
        
        // 过滤出当前月的训练记录
        const currentMonthSessions = (workouts?.sessions || []).filter(session => {
            if (!session.date) return false;
            const sessionDate = new Date(session.date);
            return sessionDate.getMonth() === currentMonth && sessionDate.getFullYear() === currentYear && !session.is_deleted;
        });
        
        // 计算当前月总训练时长
        const currentMonthDuration = currentMonthSessions.reduce((sum, session) => sum + (session.duration || 0), 0);
        
        // 获取上月训练时长
        const previousMonthDuration = achievementsData?.previous_month_volume || 0;
        
        // 计算进度百分比（使用当前月与上月对比）
        const progressPercent = previousMonthDuration > 0 ? ((currentMonthDuration - previousMonthDuration) / previousMonthDuration * 100).toFixed(1) : 0;
        const progressIcon = progressPercent >= 0 ? '↑' : '↓';
        const progressColor = progressPercent >= 0 ? '#4caf50' : '#f44336';

        // 获取最近训练记录（前3条），过滤掉已删除的记录
        const recentWorkouts = (workouts?.sessions || []).filter(workout => !workout.is_deleted).slice(0, 3);

        // 获取个人最佳记录（前3条）
        const personalBestsArray = Array.isArray(personalBests?.personal_bests) ? personalBests.personal_bests : Array.isArray(personalBests) ? personalBests : [];
        const topPersonalBests = personalBestsArray.slice(0, 3);

        // 获取身体指标（最新的一条）
        let latestBodyMetric = null;
        let bmi = null;
        let bmiCategory = '';
        let bmiColor = '';
        const metricsArray = bodyMetrics?.metrics || bodyMetrics || [];
        if (metricsArray.length > 0) {
            // 按日期倒序排序，确保获取最新的数据
            metricsArray.sort((a, b) => new Date(b.recorded_at) - new Date(a.recorded_at));
            latestBodyMetric = metricsArray[0];
            
            // 计算BMI
            if (latestBodyMetric.height > 0 && latestBodyMetric.weight > 0) {
                const heightInMeters = latestBodyMetric.height / 100;
                bmi = latestBodyMetric.weight / (heightInMeters * heightInMeters);
                
                // 确定BMI分类和颜色
                if (bmi < 18.5) {
                    bmiCategory = '偏瘦';
                    bmiColor = '#3498db';
                } else if (bmi < 24) {
                    bmiCategory = '正常';
                    bmiColor = '#27ae60';
                } else if (bmi < 28) {
                    bmiCategory = '超重';
                    bmiColor = '#f39c12';
                } else {
                    bmiCategory = '肥胖';
                    bmiColor = '#e74c3c';
                }
            }
        }

        container.innerHTML = `
            <div class="dashboard-grid">
                <div class="stat-card">
                    <h3>总训练次数</h3>
                    <div class="stat-value">${totalWorkouts}</div>
                    <div class="stat-label">次</div>
                </div>
                <div class="stat-card">
                    <h3>总训练时长</h3>
                    <div class="stat-value">${Math.floor(totalDuration / 60)}h ${totalDuration % 60}m</div>
                    <div class="stat-label">小时</div>
                    ${previousMonthDuration > 0 ? `
                    <div class="stat-progress" style="margin-top: 10px; font-size: 12px; color: ${progressColor};">
                        对比上月: ${progressIcon} ${Math.abs(progressPercent)}% (${progressPercent >= 0 ? '增加' : '减少'})
                    </div>
                    ` : '<div class="stat-progress" style="margin-top: 10px; font-size: 12px; color: #666;">暂无上月数据</div>'}
                </div>
                <div class="stat-card">
                    <h3>平均训练时长</h3>
                    <div class="stat-value">${avgDuration}分钟</div>
                    <div class="stat-label">分钟/次</div>
                </div>
                <div class="stat-card">
                    <h3>连续训练天数</h3>
                    <div class="stat-value">${consecutiveDays}天</div>
                    <div class="stat-label">天</div>
                    <div class="stat-sub" style="margin-top: 10px; font-size: 12px; color: #666;">
                        最长连续: ${longestStreak}天
                    </div>
                </div>
                ${bmi !== null ? `
                <div class="stat-card">
                    <h3>BMI指数</h3>
                    <div class="stat-value" style="color: ${bmiColor};">${bmi.toFixed(1)}</div>
                    <div class="stat-label" style="color: ${bmiColor};">${bmiCategory}</div>
                    <div class="stat-sub" style="margin-top: 10px; font-size: 12px; color: #666;">
                        记录日期: ${new Date(latestBodyMetric.recorded_at).toLocaleDateString()}
                    </div>
                </div>
                ` : ''}
            </div>

            <div class="dashboard-sections">
                <div class="dashboard-section">
                    <h3>最近训练</h3>
                    <div class="workout-cards">
                        ${recentWorkouts.length > 0 ? recentWorkouts.map(workout => `
                            <div class="workout-card">
                                <h3>${workout.name}</h3>
                                <div class="workout-meta">
                                    <span>${new Date(workout.date).toLocaleDateString()}</span>
                                    <span>${workout.duration}分钟</span>
                                    <span>⭐ ${workout.rating}</span>
                                </div>
                                <div class="workout-actions">
                                    <button class="btn btn-sm" onclick="openWorkoutDetailModal(${workout.id})">查看详情</button>
                                </div>
                            </div>
                        `).join('') : '<div class="empty-state"><p>暂无训练记录</p><p>开始你的第一次训练吧！</p></div>'}
                    </div>
                </div>

                <div class="dashboard-section">
                    <h3>个人最佳</h3>
                    <div class="personal-best-cards">
                        ${topPersonalBests.length > 0 ? topPersonalBests.map(best => `
                            <div class="personal-best-card">
                                <h3>${best.exercise}</h3>
                                <div class="personal-best-value">${best.max_weight}kg</div>
                                <div class="personal-best-date">${new Date(best.date).toLocaleDateString()}</div>
                            </div>
                        `).join('') : '<div class="empty-state"><p>暂无个人最佳记录</p><p>完成训练后会自动记录你的最佳成绩</p></div>'}
                    </div>
                </div>

                ${latestBodyMetric ? `
                <div class="dashboard-section">
                    <h3>身体指标</h3>
                    <div class="body-metrics-cards">
                        <div class="body-metric-card">
                            <h4>体重</h4>
                            <div class="metric-value">${latestBodyMetric.weight}kg</div>
                            <div class="metric-date">${new Date(latestBodyMetric.recorded_at).toLocaleDateString()}</div>
                        </div>
                        <div class="body-metric-card">
                            <h4>身高</h4>
                            <div class="metric-value">${latestBodyMetric.height}cm</div>
                            <div class="metric-date">${new Date(latestBodyMetric.recorded_at).toLocaleDateString()}</div>
                        </div>
                        <div class="body-metric-card">
                            <h4>腰围</h4>
                            <div class="metric-value">${latestBodyMetric.measurements?.waist || 0}cm</div>
                            <div class="metric-date">${new Date(latestBodyMetric.recorded_at).toLocaleDateString()}</div>
                        </div>
                        <div class="body-metric-card">
                            <h4>左上臂</h4>
                            <div class="metric-value">${latestBodyMetric.measurements?.left_arm || 0}cm</div>
                            <div class="metric-date">${new Date(latestBodyMetric.recorded_at).toLocaleDateString()}</div>
                        </div>
                        <div class="body-metric-card">
                            <h4>右上臂</h4>
                            <div class="metric-value">${latestBodyMetric.measurements?.right_arm || 0}cm</div>
                            <div class="metric-date">${new Date(latestBodyMetric.recorded_at).toLocaleDateString()}</div>
                        </div>
                    </div>
                </div>
                ` : '<div class="dashboard-section"><h3>身体指标</h3><div class="body-metrics-cards"><div class="empty-state"><p>暂无身体指标记录</p><p>前往身体指标页面记录你的数据</p></div></div></div>'}
            </div>
        `;
    } catch (error) {
        container.innerHTML = '<div class="empty-state"><h3>加载仪表盘数据失败</h3><p>请稍后再试。</p></div>';
        console.error('加载仪表盘失败:', error);
    }
}

// 初始化仪表盘训练频率图表
function initDashboardFrequencyChart(labels, data) {
    const ctx = document.getElementById('dashboardFrequencyChart');
    if (!ctx) return;
    
    // 检查Chart是否已加载
    if (typeof Chart === 'undefined') {
        console.warn('Chart.js未加载，无法初始化图表');
        return;
    }

    // 获取当前主题的图表配置
    const themeConfig = getChartThemeConfig();

    new Chart(ctx, {
        type: 'bar',
        data: {
            labels: labels,
            datasets: [{
                label: '训练次数',
                data: data,
                backgroundColor: 'rgba(54, 162, 235, 0.7)',
                borderColor: 'rgba(54, 162, 235, 1)',
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: {
                    display: false
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    ticks: {
                        stepSize: 1,
                        font: {
                            size: 13,
                            weight: '600'
                        },
                        color: themeConfig.ticksColor,
                        padding: 10
                    },
                    grid: {
                        color: themeConfig.gridColor,
                        lineWidth: 1,
                        drawBorder: false
                    },
                    border: {
                        color: themeConfig.borderColor,
                        width: 1
                    }
                },
                x: {
                    ticks: {
                        font: {
                            size: 13,
                            weight: '600'
                        },
                        color: themeConfig.ticksColor,
                        padding: 10
                    },
                    grid: {
                        color: themeConfig.gridColor,
                        lineWidth: 1,
                        drawBorder: false
                    },
                    border: {
                        color: themeConfig.borderColor,
                        width: 1
                    }
                }
            }
        }
    });
}

// 初始化练时长分布图表
function initDashboardDurationChart(workouts) {
    const ctx = document.getElementById('dashboardDurationChart');
    if (!ctx) return;
    
    // 检查Chart是否已加载
    if (typeof Chart === 'undefined') {
        console.warn('Chart.js未加载，无法初始化图表');
        return;
    }

    // 处理训练时长数据
    const durationRanges = {
        '0-30分钟': 0,
        '30-60分钟': 0,
        '60-90分钟': 0,
        '90-120分钟': 0,
        '120分钟以上': 0
    };

    workouts.forEach(workout => {
        const duration = workout.duration || 0;
        if (duration < 30) {
            durationRanges['0-30分钟']++;
        } else if (duration < 60) {
            durationRanges['30-60分钟']++;
        } else if (duration < 90) {
            durationRanges['60-90分钟']++;
        } else if (duration < 120) {
            durationRanges['90-120分钟']++;
        } else {
            durationRanges['120分钟以上']++;
        }
    });

    const labels = Object.keys(durationRanges);
    const data = Object.values(durationRanges);

    new Chart(ctx, {
        type: 'doughnut',
        data: {
            labels: labels,
            datasets: [{
                data: data,
                backgroundColor: [
                    'rgba(255, 99, 132, 0.7)',
                    'rgba(54, 162, 235, 0.7)',
                    'rgba(255, 206, 86, 0.7)',
                    'rgba(75, 192, 192, 0.7)',
                    'rgba(153, 102, 255, 0.7)'
                ],
                borderColor: [
                    'rgba(255, 99, 132, 1)',
                    'rgba(54, 162, 235, 1)',
                    'rgba(255, 206, 86, 1)',
                    'rgba(75, 192, 192, 1)',
                    'rgba(153, 102, 255, 1)'
                ],
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: {
                    position: 'bottom'
                }
            }
        }
    });
}

// 计算月度训练频率，过滤掉已删除的记录
function calculateMonthlyFrequency(sessions) {
    // 确保输入是数组
    if (!Array.isArray(sessions)) {
        return {};
    }
    
    // 过滤掉已删除的训练记录
    const activeSessions = sessions.filter(session => !session.is_deleted);
    
    // 按月份分组计算训练次数
    const monthlyFrequency = {};
    
    activeSessions.forEach(session => {
        if (session.date) {
            // 提取月份（格式：YYYY-MM）
            const date = new Date(session.date);
            if (!isNaN(date.getTime())) {
                const monthKey = date.toISOString().slice(0, 7); // 格式：YYYY-MM
                if (monthlyFrequency[monthKey]) {
                    monthlyFrequency[monthKey]++;
                } else {
                    monthlyFrequency[monthKey] = 1;
                }
            }
        }
    });
    
    // 按月份从左到右排序
    const sortedMonthlyFrequency = {};
    Object.keys(monthlyFrequency)
        .sort() // 按字典序排序，YYYY-MM 格式自然会按月份排序
        .forEach(key => {
            sortedMonthlyFrequency[key] = monthlyFrequency[key];
        });
    
    return sortedMonthlyFrequency;
}

// 计算每周训练频率，过滤掉已删除的记录
function calculateWeeklyFrequency(sessions) {
    // 确保输入是数组
    if (!Array.isArray(sessions)) {
        return {};
    }
    
    // 过滤掉已删除的训练记录
    const activeSessions = sessions.filter(session => !session.is_deleted);
    
    // 先收集所有训练日期并去重
    const uniqueDates = new Set();
    let latestDate = null;
    
    activeSessions.forEach(session => {
        if (session.date) {
            const date = new Date(session.date);
            if (!isNaN(date.getTime())) {
                const dateStr = date.toISOString().slice(0, 10);
                uniqueDates.add(dateStr);
                
                // 更新最晚日期
                if (!latestDate || date > latestDate) {
                    latestDate = date;
                }
            }
        }
    });
    
    // 如果没有训练记录，返回空对象
    if (!latestDate) {
        return {};
    }
    
    // 生成最近四周的周期
    const periodMap = new Map();
    
    // 从当前日期开始，向前推4周
    let currentStart = new Date(latestDate);
    // 调整到本周的开始（周一）
    currentStart.setDate(currentStart.getDate() - currentStart.getDay() + 1);
    
    // 生成最近四周的周期
    for (let i = 3; i >= 0; i--) {
        const periodStart = new Date(currentStart);
        periodStart.setDate(currentStart.getDate() - (i * 7));
        const periodEnd = new Date(periodStart);
        periodEnd.setDate(periodStart.getDate() + 6);
        
        // 格式：YYYY-MM-DD ~ YYYY-MM-DD
        const periodStartStr = periodStart.toISOString().slice(0, 10);
        const periodEndStr = periodEnd.toISOString().slice(0, 10);
        const periodKey = `${periodStartStr} ~ ${periodEndStr}`;
        
        // 计算该周期内的训练次数
        let count = 0;
        activeSessions.forEach(session => {
            if (session.date) {
                const sessionDate = new Date(session.date);
                if (!isNaN(sessionDate.getTime())) {
                    // 检查该训练日期是否在当前周期内
                    if (sessionDate >= periodStart && sessionDate <= periodEnd) {
                        count++;
                    }
                }
            }
        });
        
        // 添加该周期（无论是否有训练记录）
        periodMap.set(periodStartStr, { key: periodKey, count: count });
    }
    
    // 按周期从左到右排序
    const sortedWeeklyFrequency = {};
    Array.from(periodMap.keys())
        .sort()
        .forEach(startStr => {
            const periodInfo = periodMap.get(startStr);
            sortedWeeklyFrequency[periodInfo.key] = periodInfo.count;
        });
    
    return sortedWeeklyFrequency;
}

// 计算本月训练次数，过滤掉已删除的记录
function calculateCurrentMonthWorkouts(sessions) {
    // 确保输入是数组
    if (!Array.isArray(sessions)) {
        return 0;
    }
    
    // 过滤掉已删除的训练记录
    const activeSessions = sessions.filter(session => !session.is_deleted);
    
    const now = new Date();
    const currentMonth = now.toISOString().slice(0, 7); // 格式：YYYY-MM
    
    return activeSessions.filter(session => {
        if (session.date) {
            const sessionMonth = new Date(session.date).toISOString().slice(0, 7);
            return sessionMonth === currentMonth;
        }
        return false;
    }).length;
}

// 计算新的个人最佳记录数量
function calculateNewPersonalBestsCount(personalBests) {
    // 确保输入有效
    if (!personalBests) {
        return 0;
    }
    
    const personalBestsList = personalBests.personal_bests || personalBests || [];
    if (!Array.isArray(personalBestsList)) {
        return 0;
    }
    
    // 假设最近30天内的记录为新记录
    const thirtyDaysAgo = new Date();
    thirtyDaysAgo.setDate(thirtyDaysAgo.getDate() - 30);
    
    return personalBestsList.filter(best => {
        if (best.date) {
            const bestDate = new Date(best.date);
            return bestDate >= thirtyDaysAgo;
        }
        return false;
    }).length;
}

// 计算月环比变化
function calculateMonthOverMonthChange(sessions) {
    // 确保输入是数组
    if (!Array.isArray(sessions)) {
        return 0;
    }
    
    const now = new Date();
    const currentMonth = now.toISOString().slice(0, 7); // 格式：YYYY-MM
    
    // 计算上个月
    const lastMonth = new Date(now);
    lastMonth.setMonth(lastMonth.getMonth() - 1);
    const lastMonthKey = lastMonth.toISOString().slice(0, 7);
    
    // 计算本月平均时长
    const currentMonthSessions = sessions.filter(session => {
        if (session.date) {
            const sessionMonth = new Date(session.date).toISOString().slice(0, 7);
            return sessionMonth === currentMonth;
        }
        return false;
    });
    
    const currentMonthAvg = currentMonthSessions.length > 0 
        ? currentMonthSessions.reduce((sum, session) => sum + (session.duration || 0), 0) / currentMonthSessions.length
        : 0;
    
    // 计算上个月平均时长
    const lastMonthSessions = sessions.filter(session => {
        if (session.date) {
            const sessionMonth = new Date(session.date).toISOString().slice(0, 7);
            return sessionMonth === lastMonthKey;
        }
        return false;
    });
    
    const lastMonthAvg = lastMonthSessions.length > 0 
        ? lastMonthSessions.reduce((sum, session) => sum + (session.duration || 0), 0) / lastMonthSessions.length
        : 0;
    
    // 计算变化
    const change = currentMonthAvg - lastMonthAvg;
    return Math.round(change * 10) / 10; // 保留一位小数
}

// 计算训练部位分布，只计算每个动作一次，不计算组数
function calculateMuscleDistribution(sessions) {
    // 确保输入是数组
    if (!Array.isArray(sessions)) {
        console.log('输入不是数组，返回空对象');
        return {};
    }
    
    console.log('原始训练记录数量:', sessions.length);
    
    // 过滤掉已删除的训练记录
    const activeSessions = sessions.filter(session => !session.is_deleted);
    console.log('有效训练记录数量:', activeSessions.length);
    
    // 用于存储肌肉群分布
    const muscleDistribution = {};
    let totalExercises = 0;
    let uncategorizedExercises = 0;
    
    // 遍历所有训练记录
    activeSessions.forEach(session => {
        if (session.details && session.details.length > 0) {
            console.log(`训练 ${session.id || session.name} 包含 ${session.details.length} 个动作`);
            // 使用Set来跟踪每个训练中已经计算过的动作，确保每个动作只计算一次
            const seenExercises = new Set();
            
            // 遍历训练中的每个动作
            session.details.forEach(detail => {
                if (detail.exercise) {
                    // 创建动作唯一标识，避免重复计算
                    const exerciseKey = detail.exercise.id || detail.exercise.name;
                    
                    // 如果这个动作在本次训练中还没有计算过
                    if (!seenExercises.has(exerciseKey)) {
                        // 标记为已计算
                        seenExercises.add(exerciseKey);
                        totalExercises++;
                        
                        // 优先使用动作的肌肉群作为部位分类
                        let category = detail.exercise.muscle_group;
                        
                        // 如果没有肌肉群信息，使用动作分类
                        if (!category && detail.exercise.category) {
                            category = detail.exercise.category;
                        }
                        
                        // 如果有有效的分类，进行计数
                        if (category) {
                            if (muscleDistribution[category]) {
                                muscleDistribution[category]++;
                            } else {
                                muscleDistribution[category] = 1;
                            }
                        } else {
                            // 对于未分类的动作，归为"其他"
                            if (muscleDistribution['其他']) {
                                muscleDistribution['其他']++;
                            } else {
                                muscleDistribution['其他'] = 1;
                            }
                            uncategorizedExercises++;
                            console.log(`未分类的动作: ${detail.exercise.name || '未知动作'}`);
                        }
                    }
                }
            });
        }
    });
    
    console.log('总动作数量:', totalExercises);
    console.log('未分类动作数量:', uncategorizedExercises);
    console.log('最终分布:', muscleDistribution);
    
    return muscleDistribution;
}

// 计算训练强度分析，基于训练时长和评分
function calculateTrainingIntensity(sessions) {
    // 确保输入是数组
    if (!Array.isArray(sessions)) {
        return {
            averageIntensity: 0,
            intensityByMonth: {},
            intensityDistribution: {
                '低强度': 0,
                '中等强度': 0,
                '高强度': 0
            }
        };
    }
    
    // 过滤掉已删除的训练记录
    const activeSessions = sessions.filter(session => !session.is_deleted);
    
    // 用于存储强度数据
    let totalIntensity = 0;
    let intensityCount = 0;
    const intensityByMonth = {};
    const intensityDistribution = {
        '低强度': 0,
        '中等强度': 0,
        '高强度': 0
    };
    
    // 遍历所有训练记录
    activeSessions.forEach(session => {
        if (session.duration && session.rating) {
            // 计算强度值：时长（分钟） * 评分（1-5） / 60，得到每小时的评分
            const intensity = (session.duration * session.rating) / 60;
            totalIntensity += intensity;
            intensityCount++;
            
            // 按月份分组
            if (session.date) {
                const date = new Date(session.date);
                if (!isNaN(date.getTime())) {
                    const monthKey = date.toISOString().slice(0, 7); // 格式：YYYY-MM
                    if (intensityByMonth[monthKey]) {
                        intensityByMonth[monthKey].total += intensity;
                        intensityByMonth[monthKey].count++;
                    } else {
                        intensityByMonth[monthKey] = {
                            total: intensity,
                            count: 1
                        };
                    }
                }
            }
            
            // 按强度等级分类
            if (intensity < 2) {
                intensityDistribution['低强度']++;
            } else if (intensity < 4) {
                intensityDistribution['中等强度']++;
            } else {
                intensityDistribution['高强度']++;
            }
        }
    });
    
    // 计算月度平均强度并按日期排序
    const monthlyAverageIntensity = {};
    for (const [month, data] of Object.entries(intensityByMonth)) {
        monthlyAverageIntensity[month] = data.count > 0 ? (data.total / data.count).toFixed(2) : 0;
    }
    
    // 按月份从左到右排序
    const sortedMonthlyAverageIntensity = {};
    Object.keys(monthlyAverageIntensity)
        .sort() // 按字典序排序，YYYY-MM 格式自然会按月份排序
        .forEach(key => {
            sortedMonthlyAverageIntensity[key] = monthlyAverageIntensity[key];
        });
    
    // 计算总体平均强度
    const averageIntensity = intensityCount > 0 ? (totalIntensity / intensityCount).toFixed(2) : 0;
    
    return {
        averageIntensity,
        intensityByMonth: sortedMonthlyAverageIntensity,
        intensityDistribution
    };
}

// 计算训练一致性分析，分析每周训练天数的稳定性
function calculateTrainingConsistency(sessions) {
    // 确保输入是数组
    if (!Array.isArray(sessions)) {
        return {
            consistencyScore: 0,
            weeklyTrainingDays: {},
            averageDaysPerWeek: 0
        };
    }
    
    // 过滤掉已删除的训练记录
    const activeSessions = sessions.filter(session => !session.is_deleted);
    
    // 先收集所有训练日期并去重
    const uniqueDates = new Set();
    let latestDate = null;
    
    activeSessions.forEach(session => {
        if (session.date) {
            const date = new Date(session.date);
            if (!isNaN(date.getTime())) {
                const dateStr = date.toISOString().slice(0, 10);
                uniqueDates.add(dateStr);
                
                // 更新最晚日期
                if (!latestDate || date > latestDate) {
                    latestDate = date;
                }
            }
        }
    });
    
    // 如果没有训练记录，返回空对象
    if (!latestDate) {
        return {
            consistencyScore: 0,
            weeklyTrainingDays: {},
            averageDaysPerWeek: 0
        };
    }
    
    // 生成最近四周的周期
    const periodMap = new Map();
    
    // 从当前日期开始，向前推4周
    let currentStart = new Date(latestDate);
    // 调整到本周的开始（周一）
    currentStart.setDate(currentStart.getDate() - currentStart.getDay() + 1);
    
    // 生成最近四周的周期
    for (let i = 3; i >= 0; i--) {
        const periodStart = new Date(currentStart);
        periodStart.setDate(currentStart.getDate() - (i * 7));
        const periodEnd = new Date(periodStart);
        periodEnd.setDate(periodStart.getDate() + 6);
        
        // 格式：YYYY-MM-DD ~ YYYY-MM-DD
        const periodStartStr = periodStart.toISOString().slice(0, 10);
        const periodEndStr = periodEnd.toISOString().slice(0, 10);
        const periodKey = `${periodStartStr} ~ ${periodEndStr}`;
        
        // 计算该周期内的训练天数
        const trainingDays = new Set();
        activeSessions.forEach(session => {
            if (session.date) {
                const sessionDate = new Date(session.date);
                if (!isNaN(sessionDate.getTime())) {
                    // 检查该训练日期是否在当前周期内
                    if (sessionDate >= periodStart && sessionDate <= periodEnd) {
                        const dayKey = sessionDate.toISOString().slice(0, 10);
                        trainingDays.add(dayKey);
                    }
                }
            }
        });
        
        // 添加该周期
        periodMap.set(periodStartStr, { key: periodKey, days: trainingDays });
    }
    
    // 计算每个周期的训练天数
    const weeklyDaysCount = {};
    let totalDays = 0;
    let totalWeeks = 0;
    
    for (const [startStr, periodInfo] of periodMap.entries()) {
        const dayCount = periodInfo.days.size;
        weeklyDaysCount[periodInfo.key] = dayCount;
        totalDays += dayCount;
        totalWeeks++;
    }
    
    // 按周期从左到右排序
    const sortedWeeklyDaysCount = {};
    Array.from(periodMap.keys())
        .sort()
        .forEach(startStr => {
            const periodInfo = periodMap.get(startStr);
            sortedWeeklyDaysCount[periodInfo.key] = periodInfo.days.size;
        });
    
    // 计算平均每周训练天数
    const averageDaysPerWeek = totalWeeks > 0 ? (totalDays / totalWeeks).toFixed(2) : 0;
    
    // 计算一致性分数（基于每周训练天数的标准差）
    let consistencyScore = 0;
    if (totalWeeks > 1) {
        // 计算标准差
        const dayCounts = Array.from(periodMap.values()).map(info => info.days.size);
        const mean = totalDays / totalWeeks;
        const squaredDifferences = dayCounts.map(count => Math.pow(count - mean, 2));
        const variance = squaredDifferences.reduce((sum, diff) => sum + diff, 0) / (totalWeeks - 1);
        const standardDeviation = Math.sqrt(variance);
        
        // 一致性分数：标准差越小，一致性越高，转换为0-100的分数
        consistencyScore = Math.max(0, Math.min(100, 100 - (standardDeviation * 20))).toFixed(2);
    } else if (totalWeeks === 1) {
        // 只有一周数据时，根据训练天数计算分数
        const dayCount = Array.from(periodMap.values())[0].days.size;
        consistencyScore = (dayCount * 14.29).toFixed(2); // 7天 * 14.29 ≈ 100
    }
    
    return {
        consistencyScore,
        weeklyTrainingDays: sortedWeeklyDaysCount,
        averageDaysPerWeek
    };
}

// 计算月度对比分析
function calculateMonthlyComparison(sessions) {
    // 确保输入是数组
    if (!Array.isArray(sessions)) {
        return {
            currentMonth: {
                count: 0,
                totalDuration: 0,
                totalRating: 0
            },
            previousMonth: {
                count: 0,
                totalDuration: 0,
                totalRating: 0
            },
            lastYearSameMonth: {
                count: 0,
                totalDuration: 0,
                totalRating: 0
            },
            comparisons: {}
        };
    }
    
    // 过滤掉已删除的训练记录
    const activeSessions = sessions.filter(session => !session.is_deleted);
    
    // 获取当前日期
    const now = new Date();
    const currentYear = now.getFullYear();
    const currentMonth = now.getMonth();
    
    // 计算当前月、上月、去年同期
    const currentMonthKey = now.toISOString().slice(0, 7); // 格式：YYYY-MM
    
    // 更可靠的方法计算上月
    const previousMonthDate = new Date(now);
    previousMonthDate.setDate(1); // 设为本月1号
    previousMonthDate.setMonth(previousMonthDate.getMonth() - 1); // 减一个月
    const previousMonthKey = previousMonthDate.toISOString().slice(0, 7);
    
    const lastYearSameMonthDate = new Date(currentYear - 1, currentMonth, 1);
    const lastYearSameMonthKey = lastYearSameMonthDate.toISOString().slice(0, 7);
    
    console.log('月度对比分析 - 当前月:', currentMonthKey);
    console.log('月度对比分析 - 上月:', previousMonthKey);
    console.log('月度对比分析 - 去年同期:', lastYearSameMonthKey);
    console.log('月度对比分析 - 训练记录数量:', activeSessions.length);
    
    // 用于存储月度数据
    const monthlyData = {
        [currentMonthKey]: {
            count: 0,
            totalDuration: 0,
            totalRating: 0
        },
        [previousMonthKey]: {
            count: 0,
            totalDuration: 0,
            totalRating: 0
        },
        [lastYearSameMonthKey]: {
            count: 0,
            totalDuration: 0,
            totalRating: 0
        }
    };
    
    // 遍历所有训练记录
    activeSessions.forEach(session => {
        if (session.date) {
            const date = new Date(session.date);
            if (!isNaN(date.getTime())) {
                const sessionMonthKey = date.toISOString().slice(0, 7);
                
                console.log('月度对比分析 - 训练记录日期:', session.date, '转换后月份:', sessionMonthKey);
                
                // 只处理当前月、上月、去年同期
                if (monthlyData[sessionMonthKey]) {
                    console.log('月度对比分析 - 匹配到月份:', sessionMonthKey);
                    monthlyData[sessionMonthKey].count++;
                    monthlyData[sessionMonthKey].totalDuration += session.duration || 0;
                    monthlyData[sessionMonthKey].totalRating += session.rating || 0;
                }
            }
        }
    });
    
    console.log('月度对比分析 - 计算结果:', monthlyData);
    
    // 计算对比数据
    const comparisons = {};
    
    // 与上月对比
    if (monthlyData[previousMonthKey].count > 0) {
        const countChange = ((monthlyData[currentMonthKey].count - monthlyData[previousMonthKey].count) / monthlyData[previousMonthKey].count * 100).toFixed(1);
        const durationChange = ((monthlyData[currentMonthKey].totalDuration - monthlyData[previousMonthKey].totalDuration) / monthlyData[previousMonthKey].totalDuration * 100).toFixed(1);
        
        comparisons.vsPreviousMonth = {
            countChange,
            durationChange
        };
    }
    
    // 与去年同期对比
    if (monthlyData[lastYearSameMonthKey].count > 0) {
        const countChange = ((monthlyData[currentMonthKey].count - monthlyData[lastYearSameMonthKey].count) / monthlyData[lastYearSameMonthKey].count * 100).toFixed(1);
        const durationChange = ((monthlyData[currentMonthKey].totalDuration - monthlyData[lastYearSameMonthKey].totalDuration) / monthlyData[lastYearSameMonthKey].totalDuration * 100).toFixed(1);
        
        comparisons.vsLastYearSameMonth = {
            countChange,
            durationChange
        };
    }
    
    return {
        currentMonth: monthlyData[currentMonthKey],
        previousMonth: monthlyData[previousMonthKey],
        lastYearSameMonth: monthlyData[lastYearSameMonthKey],
        comparisons
    };
}

// 计算训练时间分布
function calculateTrainingTimeDistribution(sessions) {
    // 确保输入是数组
    if (!Array.isArray(sessions)) {
        return {
            morning: 0,
            afternoon: 0,
            evening: 0,
            night: 0
        };
    }
    
    // 过滤掉已删除的训练记录
    const activeSessions = sessions.filter(session => !session.is_deleted);
    
    // 用于存储时间分布
    const timeDistribution = {
        '早上 (6:00-12:00)': 0,
        '下午 (12:00-18:00)': 0,
        '晚上 (18:00-23:00)': 0,
        '深夜 (23:00-6:00)': 0
    };
    
    // 遍历所有训练记录
    activeSessions.forEach(session => {
        if (session.date) {
            const date = new Date(session.date);
            if (!isNaN(date.getTime())) {
                const hour = date.getHours();
                
                if (hour >= 6 && hour < 12) {
                    timeDistribution['早上 (6:00-12:00)']++;
                } else if (hour >= 12 && hour < 18) {
                    timeDistribution['下午 (12:00-18:00)']++;
                } else if (hour >= 18 && hour < 23) {
                    timeDistribution['晚上 (18:00-23:00)']++;
                } else {
                    timeDistribution['深夜 (23:00-6:00)']++;
                }
            }
        }
    });
    
    return timeDistribution;
}

// 计算动作多样性分析
function calculateExerciseDiversity(sessions) {
    // 确保输入是数组
    if (!Array.isArray(sessions)) {
        return {
            totalUniqueExercises: 0,
            monthlyDiversity: {},
            topExercises: []
        };
    }
    
    // 过滤掉已删除的训练记录
    const activeSessions = sessions.filter(session => !session.is_deleted);
    
    // 用于存储动作数据
    const allExercises = new Set();
    const monthlyExercises = {};
    const exerciseCount = {};
    const exerciseNames = {}; // 用于存储动作ID到名称的映射
    
    // 遍历所有训练记录
    activeSessions.forEach(session => {
        if (session.details && session.details.length > 0) {
            // 按月份分组
            if (session.date) {
                const date = new Date(session.date);
                if (!isNaN(date.getTime())) {
                    const monthKey = date.toISOString().slice(0, 7); // 格式：YYYY-MM
                    
                    if (!monthlyExercises[monthKey]) {
                        monthlyExercises[monthKey] = new Set();
                    }
                    
                    // 遍历训练中的每个动作
                    session.details.forEach(detail => {
                        if (detail.exercise) {
                            const exerciseId = detail.exercise.id;
                            const exerciseName = detail.exercise.name;
                            // 使用ID作为唯一标识，但同时记录名称
                            const exerciseKey = exerciseId || exerciseName;
                            allExercises.add(exerciseKey);
                            monthlyExercises[monthKey].add(exerciseKey);
                            
                            // 记录动作ID到名称的映射
                            if (exerciseId) {
                                exerciseNames[exerciseId] = exerciseName;
                            }
                            
                            // 统计动作使用次数
                            if (exerciseCount[exerciseKey]) {
                                exerciseCount[exerciseKey]++;
                            } else {
                                exerciseCount[exerciseKey] = 1;
                            }
                        }
                    });
                }
            }
        }
    });
    
    // 转换月度多样性数据
    const monthlyDiversity = {};
    for (const [month, exercises] of Object.entries(monthlyExercises)) {
        monthlyDiversity[month] = exercises.size;
    }
    
    // 按月份从左到右排序
    const sortedMonthlyDiversity = {};
    Object.keys(monthlyDiversity)
        .sort() // 按字典序排序，YYYY-MM 格式自然会按月份排序
        .forEach(key => {
            sortedMonthlyDiversity[key] = monthlyDiversity[key];
        });
    
    // 获取使用最多的动作，确保使用动作名称而不是ID
    const topExercises = Object.entries(exerciseCount)
        .sort((a, b) => b[1] - a[1])
        .slice(0, 10)
        .map(([key, count]) => {
            // 如果key是动作ID，尝试映射到名称
            const displayName = exerciseNames[key] || key;
            return { name: displayName, count };
        });
    
    return {
        totalUniqueExercises: allExercises.size,
        monthlyDiversity: sortedMonthlyDiversity,
        topExercises
    };
}

// 初始化仪表盘月度训练频率图表
function initDashboardMonthlyChart(monthlyData) {
    const ctx = document.getElementById('dashboardMonthlyChart');
    if (!ctx) return;
    
    // 检查Chart是否已加载
    if (typeof Chart === 'undefined') {
        console.warn('Chart.js未加载，无法初始化图表');
        return;
    }

    // 处理月度数据
    let monthlyLabels = [];
    let monthlyValues = [];
    
    if (typeof monthlyData === 'object' && monthlyData !== null) {
        // 获取当前日期，用于过滤未来数据
        const now = new Date();
        
        // 过滤掉未来的日期数据
        const filteredData = {};
        for (const [key, value] of Object.entries(monthlyData)) {
            const date = new Date(key);
            if (!isNaN(date.getTime()) && date <= now) {
                filteredData[key] = value;
            }
        }
        
        // 从过滤后的数据中提取标签和值
        monthlyLabels = Object.keys(filteredData);
        monthlyValues = Object.values(filteredData);
        
        // 处理日期标签，确保格式正确
        monthlyLabels = monthlyLabels.map(label => {
            const date = new Date(label);
            if (!isNaN(date.getTime())) {
                return date.toLocaleDateString('zh-CN', {
                    year: 'numeric',
                    month: 'short'
                });
            }
            return label;
        });
    }

    new Chart(ctx, {
        type: 'bar',
        data: {
            labels: monthlyLabels,
            datasets: [{
                label: '训练次数',
                data: monthlyValues,
                backgroundColor: 'rgba(75, 192, 192, 0.7)',
                borderColor: 'rgba(75, 192, 192, 1)',
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: {
                    display: false
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    ticks: {
                        stepSize: 1,
                        font: {
                            size: 13,
                            weight: '600'
                        },
                        color: '#E5E7EB',
                        padding: 10
                    },
                    grid: {
                        color: 'rgba(255, 255, 255, 0.15)',
                        lineWidth: 1,
                        drawBorder: false
                    },
                    border: {
                        color: 'rgba(255, 255, 255, 0.3)',
                        width: 1
                    }
                },
                x: {
                    ticks: {
                        font: {
                            size: 13,
                            weight: '600'
                        },
                        color: '#E5E7EB',
                        padding: 10
                    },
                    grid: {
                        color: 'rgba(255, 255, 255, 0.15)',
                        lineWidth: 1,
                        drawBorder: false
                    },
                    border: {
                        color: 'rgba(255, 255, 255, 0.3)',
                        width: 1
                    }
                }
            }
        }
    });
}

// 初始化仪表盘训练难度分布图表
function initDashboardDifficultyChart(workouts) {
    const ctx = document.getElementById('dashboardDifficultyChart');
    if (!ctx) return;
    
    // 检查Chart是否已加载
    if (typeof Chart === 'undefined') {
        console.warn('Chart.js未加载，无法初始化图表');
        return;
    }

    // 处理训练难度数据
    const difficultyMap = {
        '初级': 0,
        '中级': 0,
        '高级': 0
    };

    workouts.forEach(workout => {
        const difficulty = workout.difficulty || '初级';
        if (difficultyMap.hasOwnProperty(difficulty)) {
            difficultyMap[difficulty]++;
        } else {
            difficultyMap['初级']++;
        }
    });

    const labels = Object.keys(difficultyMap);
    const data = Object.values(difficultyMap);

    new Chart(ctx, {
        type: 'pie',
        data: {
            labels: labels,
            datasets: [{
                data: data,
                backgroundColor: [
                    'rgba(54, 162, 235, 0.7)',
                    'rgba(255, 206, 86, 0.7)',
                    'rgba(255, 99, 132, 0.7)'
                ],
                borderColor: [
                    'rgba(54, 162, 235, 1)',
                    'rgba(255, 206, 86, 1)',
                    'rgba(255, 99, 132, 1)'
                ],
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: {
                    position: 'bottom'
                }
            }
        }
    });
}

// 数据分析页面图表函数

// 初始化数据分析页面每周训练频率图表
function initAnalyticsFrequencyChart(labels, data) {
    const ctx = document.getElementById('analyticsFrequencyChart');
    if (!ctx) return;
    
    // 检查Chart是否已加载
    if (typeof Chart === 'undefined') {
        console.warn('Chart.js未加载，无法初始化图表');
        return;
    }

    new Chart(ctx, {
        type: 'bar',
        data: {
            labels: labels,
            datasets: [{
                label: '训练次数',
                data: data,
                backgroundColor: 'rgba(54, 162, 235, 0.7)',
                borderColor: 'rgba(54, 162, 235, 1)',
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: {
                    display: false
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    ticks: {
                        stepSize: 1,
                        font: {
                            size: 13,
                            weight: '600'
                        },
                        color: '#E5E7EB',
                        padding: 10
                    },
                    grid: {
                        color: 'rgba(255, 255, 255, 0.15)',
                        lineWidth: 1,
                        drawBorder: false
                    },
                    border: {
                        color: 'rgba(255, 255, 255, 0.3)',
                        width: 1
                    }
                },
                x: {
                    ticks: {
                        font: {
                            size: 13,
                            weight: '600'
                        },
                        color: '#E5E7EB',
                        padding: 10
                    },
                    grid: {
                        color: 'rgba(255, 255, 255, 0.15)',
                        lineWidth: 1,
                        drawBorder: false
                    },
                    border: {
                        color: 'rgba(255, 255, 255, 0.3)',
                        width: 1
                    }
                }
            }
        }
    });
}

// 初始化数据分析页面训练时长分布图表
function initAnalyticsDurationChart(workouts) {
    const ctx = document.getElementById('analyticsDurationChart');
    if (!ctx) return;
    
    // 检查Chart是否已加载
    if (typeof Chart === 'undefined') {
        console.warn('Chart.js未加载，无法初始化图表');
        return;
    }

    // 处理训练时长数据
    const durationRanges = {
        '0-30分钟': 0,
        '30-60分钟': 0,
        '60-90分钟': 0,
        '90-120分钟': 0,
        '120分钟以上': 0
    };

    workouts.forEach(workout => {
        const duration = workout.duration || 0;
        if (duration < 30) {
            durationRanges['0-30分钟']++;
        } else if (duration < 60) {
            durationRanges['30-60分钟']++;
        } else if (duration < 90) {
            durationRanges['60-90分钟']++;
        } else if (duration < 120) {
            durationRanges['90-120分钟']++;
        } else {
            durationRanges['120分钟以上']++;
        }
    });

    const labels = Object.keys(durationRanges);
    const data = Object.values(durationRanges);

    new Chart(ctx, {
        type: 'doughnut',
        data: {
            labels: labels,
            datasets: [{
                data: data,
                backgroundColor: [
                    'rgba(255, 99, 132, 0.7)',
                    'rgba(54, 162, 235, 0.7)',
                    'rgba(255, 206, 86, 0.7)',
                    'rgba(75, 192, 192, 0.7)',
                    'rgba(153, 102, 255, 0.7)'
                ],
                borderColor: [
                    'rgba(255, 99, 132, 1)',
                    'rgba(54, 162, 235, 1)',
                    'rgba(255, 206, 86, 1)',
                    'rgba(75, 192, 192, 1)',
                    'rgba(153, 102, 255, 1)'
                ],
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: {
                    position: 'bottom'
                }
            }
        }
    });
}

// 初始化数据分析页面训练难度分布图表
function initAnalyticsDifficultyChart(workouts) {
    const ctx = document.getElementById('analyticsDifficultyChart');
    if (!ctx) return;
    
    // 检查Chart是否已加载
    if (typeof Chart === 'undefined') {
        console.warn('Chart.js未加载，无法初始化图表');
        return;
    }

    // 处理训练难度数据
    const difficultyMap = {
        '初级': 0,
        '中级': 0,
        '高级': 0
    };

    workouts.forEach(workout => {
        const difficulty = workout.difficulty || '初级';
        if (difficultyMap.hasOwnProperty(difficulty)) {
            difficultyMap[difficulty]++;
        } else {
            difficultyMap['初级']++;
        }
    });

    const labels = Object.keys(difficultyMap);
    const data = Object.values(difficultyMap);

    new Chart(ctx, {
        type: 'pie',
        data: {
            labels: labels,
            datasets: [{
                data: data,
                backgroundColor: [
                    'rgba(54, 162, 235, 0.7)',
                    'rgba(255, 206, 86, 0.7)',
                    'rgba(255, 99, 132, 0.7)'
                ],
                borderColor: [
                    'rgba(54, 162, 235, 1)',
                    'rgba(255, 206, 86, 1)',
                    'rgba(255, 99, 132, 1)'
                ],
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: {
                    position: 'bottom'
                }
            }
        }
    });
}

// 初始化数据分析页面月度训练频率图表
function initAnalyticsMonthlyChart(monthlyData) {
    const ctx = document.getElementById('analyticsMonthlyChart');
    if (!ctx) return;
    
    // 检查Chart是否已加载
    if (typeof Chart === 'undefined') {
        console.warn('Chart.js未加载，无法初始化图表');
        return;
    }

    // 处理月度数据
    let monthlyLabels = [];
    let monthlyValues = [];
    
    if (typeof monthlyData === 'object' && monthlyData !== null) {
        // 获取当前日期，用于过滤未来数据
        const now = new Date();
        
        // 过滤掉未来的日期数据
        const filteredData = {};
        for (const [key, value] of Object.entries(monthlyData)) {
            const date = new Date(key);
            if (!isNaN(date.getTime()) && date <= now) {
                filteredData[key] = value;
            }
        }
        
        // 从过滤后的数据中提取标签和值
        monthlyLabels = Object.keys(filteredData);
        monthlyValues = Object.values(filteredData);
        
        // 处理日期标签，确保格式正确
        monthlyLabels = monthlyLabels.map(label => {
            const date = new Date(label);
            if (!isNaN(date.getTime())) {
                return date.toLocaleDateString('zh-CN', {
                    year: 'numeric',
                    month: 'short'
                });
            }
            return label;
        });
    }

    new Chart(ctx, {
        type: 'bar',
        data: {
            labels: monthlyLabels,
            datasets: [{
                label: '训练次数',
                data: monthlyValues,
                backgroundColor: 'rgba(75, 192, 192, 0.7)',
                borderColor: 'rgba(75, 192, 192, 1)',
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: {
                    display: false
                }
            },
            scales: {
                y: {
                    beginAtZero: true,
                    ticks: {
                        stepSize: 1,
                        font: {
                            size: 13,
                            weight: '600'
                        },
                        color: '#E5E7EB',
                        padding: 10
                    },
                    grid: {
                        color: 'rgba(255, 255, 255, 0.15)',
                        lineWidth: 1,
                        drawBorder: false
                    },
                    border: {
                        color: 'rgba(255, 255, 255, 0.3)',
                        width: 1
                    }
                },
                x: {
                    ticks: {
                        font: {
                            size: 13,
                            weight: '600'
                        },
                        color: '#E5E7EB',
                        padding: 10
                    },
                    grid: {
                        color: 'rgba(255, 255, 255, 0.15)',
                        lineWidth: 1,
                        drawBorder: false
                    },
                    border: {
                        color: 'rgba(255, 255, 255, 0.3)',
                        width: 1
                    }
                }
            }
        }
    });
}

// 初始化数据分析页面动作分类分布图表
function initAnalyticsCategoryChart(categoryData) {
    const ctx = document.getElementById('analyticsCategoryChart');
    if (!ctx) return;
    
    // 检查Chart是否已加载
    if (typeof Chart === 'undefined') {
        console.warn('Chart.js未加载，无法初始化图表');
        return;
    }

    // 处理分类数据
    let categoryLabels = [];
    let categoryValues = [];
    
    if (typeof categoryData === 'object' && categoryData !== null) {
        // 从数据中提取标签和值
        categoryLabels = Object.keys(categoryData);
        categoryValues = Object.values(categoryData);
    }

    new Chart(ctx, {
        type: 'pie',
        data: {
            labels: categoryLabels,
            datasets: [{
                data: categoryValues,
                backgroundColor: [
                    'rgba(255, 99, 132, 0.7)',
                    'rgba(54, 162, 235, 0.7)',
                    'rgba(255, 206, 86, 0.7)',
                    'rgba(75, 192, 192, 0.7)',
                    'rgba(153, 102, 255, 0.7)',
                    'rgba(255, 159, 64, 0.7)',
                    'rgba(199, 199, 199, 0.7)'
                ],
                borderColor: [
                    'rgba(255, 99, 132, 1)',
                    'rgba(54, 162, 235, 1)',
                    'rgba(255, 206, 86, 1)',
                    'rgba(75, 192, 192, 1)',
                    'rgba(153, 102, 255, 1)',
                    'rgba(255, 159, 64, 1)',
                    'rgba(199, 199, 199, 1)'
                ],
                borderWidth: 1
            }]
        },
        options: {
            responsive: true,
            plugins: {
                legend: {
                    position: 'bottom'
                }
            }
        }
    });
}

// 训练相关函数
async function loadWorkouts(startDate = '', endDate = '') {
    const container = document.getElementById('workouts-section');
    
    // 检查容器是否存在
    if (!container) {
        console.warn('workouts-section container not found');
        return;
    }
    
    // 显示加载状态
    container.innerHTML = '<div class="loading">加载训练记录中...</div>';

    try {
        // 构建请求URL，添加日期筛选参数
        let url = '/api/workouts';
        const params = new URLSearchParams();
        if (startDate) {
            params.append('start_date', startDate);
        }
        if (endDate) {
            params.append('end_date', endDate);
        }
        if (params.toString()) {
            url += '?' + params.toString();
        }
        
        // 调用API获取训练历史
        const response = await fetch(url, {
            headers: {
                'Authorization': `Bearer ${Auth.getToken()}`,
                'Content-Type': 'application/json'
            }
        });
        
        const data = await response.json();
        const workouts = data.sessions || [];

        if (workouts.length === 0) {
            container.innerHTML = '<div class="empty-state"><h3>还没有训练记录</h3><p>今天开始追踪你的训练吧！</p><button class="btn" onclick="window.location.href = \'/html/create-workout.html\'">创建训练</button></div>';
            
            // 检查updateWorkoutStats函数是否存在
            if (typeof updateWorkoutStats === 'function') {
                updateWorkoutStats([]);
            }
            return;
        }

        // 渲染训练历史表格
        container.innerHTML = `
            <table class="data-table">
                <thead>
                    <tr>
                        <th>日期</th>
                        <th>名称</th>
                        <th>时长</th>
                        <th>评分</th>
                        <th>操作</th>
                    </tr>
                </thead>
                <tbody>
                    ${workouts.map(workout => `
                        <tr>
                            <td>${new Date(workout.date).toLocaleString('zh-CN', { timeZone: 'Asia/Shanghai' })}</td>
                            <td>${workout.name}</td>
                            <td>${workout.duration}m</td>
                            <td>⭐ ${workout.rating}</td>
                            <td>
                                <button class="btn btn-sm" onclick="viewWorkout(${workout.id})">查看</button>
                                <button class="btn btn-sm" style="background-color: #e74c3c;" onclick="deleteWorkout(${workout.id})">删除</button>
                            </td>
                        </tr>
                    `).join('')}
                </tbody>
            </table>
        `;
        
        // 检查updateWorkoutStats函数是否存在
        if (typeof updateWorkoutStats === 'function') {
            updateWorkoutStats(workouts);
        }
    } catch (error) {
        container.innerHTML = '<div class="empty-state"><h3>加载训练记录失败</h3><p>请稍后再试。</p></div>';
        console.error('加载训练记录失败:', error);
        
        // 检查updateWorkoutStats函数是否存在
        if (typeof updateWorkoutStats === 'function') {
            updateWorkoutStats([]);
        }
    }
}





// 数据分析函数
async function loadAnalytics() {
    const container = document.getElementById('analytics-section');
    UI.showLoading('analytics-section');

    try {
        // 并行获取所有数据
        const [achievements, trainingFrequency, workouts, personalBests] = await Promise.all([
            API.getAchievements(),
            API.getTrainingFrequency(),
            API.getWorkouts(),
            API.getPersonalBests()
        ]);

        const achievementsData = achievements.achievements || achievements;
        
        // 过滤掉已删除的训练记录
        const activeSessions = (workouts.sessions || []).filter(session => !session.is_deleted);
        const totalWorkouts = activeSessions.length;
        const totalDuration = activeSessions.reduce((sum, session) => sum + (session.duration || 0), 0);
        const avgDuration = totalWorkouts > 0 ? (totalDuration / totalWorkouts).toFixed(1) : 0;

        // 计算个人最佳记录数量
        const personalBestsCount = (personalBests.personal_bests || personalBests || []).length;
        
        // 计算动作分类分布（只计算动作次数，不计算组数）
        const categoryCount = {};
        activeSessions.forEach(session => {
            if (session.details && session.details.length > 0) {
                session.details.forEach(detail => {
                    if (detail.exercise) {
                        // 优先使用动作的肌肉群作为部位分类
                        let category = detail.exercise.muscle_group;
                        
                        // 如果没有肌肉群信息，使用动作分类
                        if (!category && detail.exercise.category) {
                            category = detail.exercise.category;
                            // 将英文分类转换为中文
                            const categoryMap = {
                                'chest': '胸部',
                                'back': '背部',
                                'legs': '腿部',
                                'shoulders': '肩部',
                                'arms': '手臂',
                                'core': '核心',
                                'cardio': '有氧'
                            };
                            if (categoryMap[category]) {
                                category = categoryMap[category];
                            }
                        }
                        
                        if (category) {
                            if (categoryCount[category]) {
                                categoryCount[category]++;
                            } else {
                                categoryCount[category] = 1;
                            }
                        }
                    }
                });
            }
        });
        
        // 计算动作分类百分比
        const categoryPercentages = {};
        const totalExerciseCount = Object.values(categoryCount).reduce((sum, count) => sum + count, 0);
        if (totalExerciseCount > 0) {
            Object.entries(categoryCount).forEach(([category, count]) => {
                categoryPercentages[category] = Math.round((count / totalExerciseCount) * 100);
            });
        }
        
        // 获取前三个动作分类
        const topCategories = Object.entries(categoryPercentages)
            .sort((a, b) => b[1] - a[1])
            .slice(0, 3);
        
        // 构建动作分类显示文本
        let primaryCategory = '暂无数据';
        let secondaryCategories = '';
        if (topCategories.length > 0) {
            primaryCategory = `${topCategories[0][0]}: ${topCategories[0][1]}%`;
            if (topCategories.length > 1) {
                secondaryCategories = topCategories.slice(1).map(([name, percentage]) => `${name}: ${percentage}%`).join(', ');
            }
        }

        // 计算每周训练频率
        const weeklyFrequency = calculateWeeklyFrequency(activeSessions);
        
        // 处理每周训练频率数据
        let weeklyLabels = [];
        let weeklyValues = [];
        
        if (typeof weeklyFrequency === 'object' && weeklyFrequency !== null) {
            // 从数据中提取标签和值
            weeklyLabels = Object.keys(weeklyFrequency);
            weeklyValues = Object.values(weeklyFrequency);
            
            // 处理日期标签，确保格式正确
            weeklyLabels = weeklyLabels.map(label => {
                const date = new Date(label);
                if (!isNaN(date.getTime())) {
                    return date.toLocaleDateString('zh-CN', {
                        year: 'numeric',
                        month: 'short',
                        day: 'numeric'
                    });
                }
                return label;
            });
        }

        // 计算月度训练频率
        const monthlyFrequency = calculateMonthlyFrequency(activeSessions);

        container.innerHTML = `
            <h3>数据分析仪表盘</h3>
            <div class="dashboard-grid">
                <div class="stat-card">
                    <h3>总训练次数</h3>
                    <div class="stat-value">${totalWorkouts}</div>
                    <div class="stat-change positive">本月+${calculateCurrentMonthWorkouts(activeSessions)}</div>
                </div>
                <div class="stat-card">
                    <h3>个人最佳记录</h3>
                    <div class="stat-value">${personalBestsCount}</div>
                    <div class="stat-change positive">+${calculateNewPersonalBestsCount(personalBests)} 新记录</div>
                </div>
                <div class="stat-card">
                    <h3>平均训练时长</h3>
                    <div class="stat-value">${avgDuration}m</div>
                    <div class="stat-change positive">vs 上月+${calculateMonthOverMonthChange(activeSessions)}m</div>
                </div>
                <div class="stat-card">
                    <h3>动作分类分布</h3>
                    <div class="stat-value">${primaryCategory}</div>
                    <div class="stat-change">${secondaryCategories || '暂无数据'}</div>
                </div>
            </div>
            
            <div class="dashboard-section">
                <h3>训练数据分析</h3>
                <div class="chart-grid">
                    <div class="chart-item">
                        <h4>每周训练频率</h4>
                        <div class="chart-container">
                            <canvas id="analyticsFrequencyChart" style="max-height: 300px;"></canvas>
                        </div>
                    </div>
                    <div class="chart-item">
                        <h4>训练时长分布</h4>
                        <div class="chart-container">
                            <canvas id="analyticsDurationChart" style="max-height: 300px;"></canvas>
                        </div>
                    </div>
                    <div class="chart-item">
                        <h4>训练难度分布</h4>
                        <div class="chart-container">
                            <canvas id="analyticsDifficultyChart" style="max-height: 300px;"></canvas>
                        </div>
                    </div>
                    <div class="chart-item">
                        <h4>月度训练频率</h4>
                        <div class="chart-container">
                            <canvas id="analyticsMonthlyChart" style="max-height: 300px;"></canvas>
                        </div>
                    </div>
                    <div class="chart-item">
                        <h4>动作分类分布</h4>
                        <div class="chart-container">
                            <canvas id="analyticsCategoryChart" style="max-height: 300px;"></canvas>
                        </div>
                    </div>
                </div>
            </div>
        `;

        // 初始化图表
        initAnalyticsFrequencyChart(weeklyLabels, weeklyValues);
        initAnalyticsDurationChart(activeSessions);
        initAnalyticsDifficultyChart(activeSessions);
        initAnalyticsMonthlyChart(monthlyFrequency);
        initAnalyticsCategoryChart(categoryCount);
    } catch (error) {
        container.innerHTML = '<div class="empty-state"><h3>加载数据分析失败</h3><p>请稍后再试。</p></div>';
        console.error('加载数据分析失败:', error);
    }
}

// --- 训练计划相关函数 ---

// 加载训练计划
async function loadPlans() {
    try {
        // 加载主要计划
        await loadMainPlan();
        // 加载具体计划
        await loadSpecificPlan();
        // 计算并显示今日状态
        await calculateTodayStatus();
    } catch (error) {
        console.error('加载训练计划失败:', error);
    }
}

// 加载主要计划
async function loadMainPlan() {
    const container = document.getElementById('main-plan-content');
    const mainPlanActions = document.getElementById('main-plan-actions');
    container.innerHTML = '<div class="loading">加载中...</div>';
    
    try {
        const response = await API.getMainPlan();
        const plan = response.plan;
        
        if (plan) {
            // 计算剩余天数
            const today = new Date();
            const endDate = new Date(plan.end_date);
            const daysLeft = Math.ceil((endDate - today) / (1000 * 60 * 60 * 24));
            
            // 计算体重变化进度
            const weightChange = plan.current_weight - plan.initial_weight;
            const progress = Math.min(100, Math.max(0, (weightChange / plan.target_weight_change) * 100));
            
            container.innerHTML = `
                <div class="plan-info">
                    <h3>${plan.name}</h3>
                    <p class="plan-type">${getPlanTypeName(plan.type)}</p>
                    <div class="plan-meta">
                        <div class="meta-item">
                            <span class="meta-label">开始日期:</span>
                            <span class="meta-value">${new Date(plan.start_date).toLocaleDateString()}</span>
                        </div>
                        <div class="meta-item">
                            <span class="meta-label">结束日期:</span>
                            <span class="meta-value">${new Date(plan.end_date).toLocaleDateString()}</span>
                        </div>
                        <div class="meta-item">
                            <span class="meta-label">剩余天数:</span>
                            <span class="meta-value days-left">${daysLeft} 天</span>
                        </div>
                    </div>
                    <div class="weight-progress">
                        <h4>体重变化</h4>
                        <div class="progress-bar">
                            <div class="progress-fill" style="width: ${progress}%"></div>
                        </div>
                        <div class="progress-info">
                            <span>当前体重: ${plan.current_weight} kg</span>
                            <span>目标变化: ${plan.target_weight_change > 0 ? '+' : ''}${plan.target_weight_change} kg</span>
                            <span>已变化: ${weightChange > 0 ? '+' : ''}${weightChange.toFixed(1)} kg</span>
                        </div>
                    </div>
                </div>
            `;
            
            // 更新主要计划卡片的按钮
            mainPlanActions.innerHTML = `
                <button class="btn btn-sm" onclick="showUpdateStatusForm(${JSON.stringify(plan).replace(/"/g, '&quot;')})")>更新当前状态</button>
                <button class="btn btn-sm" onclick="showAdjustPlanForm(${JSON.stringify(plan).replace(/"/g, '&quot;')})")>调整计划目标</button>
                <button class="btn btn-sm btn-danger" onclick="deleteMainPlan()" id="delete-main-plan">删除</button>
            `;
        } else {
            // 如果计划不存在，显示空状态
            container.innerHTML = `
                <div class="empty-state">
                    <h3>还没有主要计划</h3>
                    <p>创建一个主要计划来设定你的健身目标！</p>
                    <button class="btn" onclick="showMainPlanForm()">创建主要计划</button>
                </div>
            `;
            // 隐藏所有按钮，只显示创建主要计划的按钮
            mainPlanActions.innerHTML = '';
        }
    } catch (error) {
        if (error.message === '计划不存在' || error.message.includes('未找到') || error.message.includes('404') || error.status === 404) {
            container.innerHTML = `
                <div class="empty-state">
                    <h3>还没有主要计划</h3>
                    <p>创建一个主要计划来设定你的健身目标！</p>
                    <button class="btn" onclick="showMainPlanForm()">创建主要计划</button>
                </div>
            `;
            // 隐藏所有按钮，只显示创建主要计划的按钮
            mainPlanActions.innerHTML = '';
        } else {
            container.innerHTML = `<div class="empty-state"><h3>加载主要计划失败</h3><p>错误信息: ${error.message}</p></div>`;
            console.error('加载主要计划失败:', error);
            // 隐藏所有按钮
            mainPlanActions.innerHTML = '';
        }
    }
}

// 加载具体计划
async function loadSpecificPlan() {
    const container = document.getElementById('specific-plan-content');
    container.innerHTML = '<div class="loading">加载中...</div>';
    
    try {
        const response = await API.getSpecificPlan();
        const plan = response.plan;
        
        if (plan) {
            // 解析循环天数据
            const cycleDayData = plan.cycle_day_data ? JSON.parse(plan.cycle_day_data) : [];
            
            // 统计训练日和休息日数量
            const trainingDays = cycleDayData.filter(day => day.type === 'training').length;
            const restDays = cycleDayData.filter(day => day.type === 'rest').length;
            
            // 计算今天是循环的第几天
            const today = new Date();
            const cycleLength = plan.workout_days + plan.rest_days;
            let currentDay = 0;
            if (plan.cycle_start_date) {
                const startDate = new Date(plan.cycle_start_date);
                const daysSinceStart = Math.floor((today - startDate) / (1000 * 60 * 60 * 24));
                currentDay = (daysSinceStart % cycleLength) + 1;
            } else {
                currentDay = 1;
            }
            
            // 生成训练循环HTML
            const cycleHTML = cycleDayData.map(dayData => {
                const isToday = dayData.day === currentDay;
                const dayClass = isToday ? 'cycle-day-item today' : 'cycle-day-item';
                const typeLabel = dayData.type === 'training' ? '训练日' : '休息日';
                const typeClass = dayData.type === 'training' ? 'training' : 'rest';
                
                return `
                    <div class="${dayClass}">
                        <div class="day-number">第 ${dayData.day} 天</div>
                        <div class="day-type ${typeClass}">${typeLabel}</div>
                        <div class="day-content">${dayData.part}</div>
                        ${isToday ? '<div class="today-badge">今天</div>' : ''}
                    </div>
                `;
            }).join('');
            
            container.innerHTML = `
                <div class="plan-info">
                    <h3>${plan.name}</h3>
                    <p class="plan-description">${plan.description || '无描述'}</p>
                    <div class="plan-meta">
                        <div class="meta-item">
                            <span class="meta-label">训练日数量:</span>
                            <span class="meta-value">${trainingDays} 天</span>
                        </div>
                        ${restDays > 0 ? `
                        <div class="meta-item">
                            <span class="meta-label">休息日数量:</span>
                            <span class="meta-value">${restDays} 天</span>
                        </div>
                        ` : ''}
                    </div>
                    <div class="training-cycle">
                        <h4>训练循环</h4>
                        <div class="cycle-days-container">
                            ${cycleHTML}
                        </div>
                    </div>
                </div>
            `;
            
            // 显示删除按钮和编辑按钮
            document.getElementById('delete-specific-plan').style.display = 'inline-block';
            document.getElementById('edit-specific-plan').style.display = 'inline-block';
        } else {
            // 如果计划不存在，显示空状态
            container.innerHTML = `
                <div class="empty-state">
                    <h3>还没有具体计划</h3>
                    <p>创建一个具体计划来安排你的训练循环！</p>
                    <button class="btn" onclick="showSpecificPlanForm()">创建具体计划</button>
                </div>
            `;
            // 隐藏删除按钮和编辑按钮
            document.getElementById('delete-specific-plan').style.display = 'none';
            document.getElementById('edit-specific-plan').style.display = 'none';
        }
    } catch (error) {
        if (error.message === '计划不存在' || error.message.includes('未找到') || error.message.includes('404') || error.status === 404) {
            container.innerHTML = `
                <div class="empty-state">
                    <h3>还没有具体计划</h3>
                    <p>创建一个具体计划来安排你的训练循环！</p>
                    <button class="btn" onclick="showSpecificPlanForm()">创建具体计划</button>
                </div>
            `;
            // 隐藏删除按钮和编辑按钮
            document.getElementById('delete-specific-plan').style.display = 'none';
            document.getElementById('edit-specific-plan').style.display = 'none';
        } else {
            container.innerHTML = `<div class="empty-state"><h3>加载具体计划失败</h3><p>错误信息: ${error.message}</p></div>`;
            console.error('加载具体计划失败:', error);
            // 隐藏删除按钮
            document.getElementById('delete-specific-plan').style.display = 'none';
        }
    }
}

// 计算今日训练状态
async function calculateTodayStatus() {
    const container = document.getElementById('today-status');
    
    try {
        // 获取具体计划
        let specificPlan = null;
        try {
            const specificResponse = await API.getSpecificPlan();
            specificPlan = specificResponse.plan;
        } catch (error) {
            // 忽略计划不存在的错误
        }
        
        if (specificPlan) {
            // 计算今日是训练日还是休息日
            const today = new Date();
            const cycleLength = specificPlan.workout_days + specificPlan.rest_days;
            
            // 计算今天是循环的第几天
            let currentDay = 0;
            if (specificPlan.cycle_start_date) {
                const startDate = new Date(specificPlan.cycle_start_date);
                const daysSinceStart = Math.floor((today - startDate) / (1000 * 60 * 60 * 24));
                currentDay = (daysSinceStart % cycleLength) + 1;
            } else {
                // 如果没有设置起始日期，默认从今天开始
                currentDay = 1;
            }
            
            let status = '休息日';
            let trainingParts = [];
            
            // 解析循环天数据
            const cycleDayData = specificPlan.cycle_day_data ? JSON.parse(specificPlan.cycle_day_data) : [];
            
            // 获取今日的训练部位
            if (currentDay > 0 && currentDay <= cycleDayData.length) {
                const todayData = cycleDayData[currentDay - 1];
                if (todayData && todayData.type === 'training') {
                    status = '训练日';
                    trainingParts = [todayData.part];
                }
            }
            
            container.innerHTML = `
                <div class="status-info">
                    <div class="status-type ${status === '训练日' ? 'training-day' : 'rest-day'}">
                        ${status}
                    </div>
                    <div class="cycle-day-info">
                        <span>循环第 ${currentDay} 天</span>
                        <button class="btn-small" onclick="editCycleDay(${currentDay})">修改</button>
                    </div>
                    ${trainingParts.length > 0 ? `
                        <div class="status-parts">
                            <h4>今日训练部位:</h4>
                            <ul class="parts-list">
                                ${trainingParts.map(part => `<li>${part}</li>`).join('')}
                            </ul>
                        </div>
                    ` : ''}
                </div>
            `;
        } else {
            container.innerHTML = `
                <div class="empty-state">
                    <h3>还没有具体计划</h3>
                    <p>创建一个具体计划来查看今日训练状态！</p>
                    <button class="btn" onclick="showSpecificPlanForm()">创建具体计划</button>
                </div>
            `;
        }
    } catch (error) {
        container.innerHTML = `<div class="empty-state"><h3>计算今日状态失败</h3><p>错误信息: ${error.message}</p></div>`;
        console.error('计算今日状态失败:', error);
    }
}

// 训练悬浮窗功能
function checkTrainingStateAndShowFloatingWindow() {
    // 检查是否有正在进行的训练
    const savedState = localStorage.getItem('trainingState');
    if (savedState) {
        try {
            const trainingState = JSON.parse(savedState);
            if (trainingState.isTrainingStarted) {
                // 创建并显示悬浮窗
                createAndShowFloatingWindow(trainingState);
            }
        } catch (error) {
            console.error('解析训练状态失败:', error);
        }
    }
}

// 创建并显示训练悬浮窗
function createAndShowFloatingWindow(trainingState) {
    // 检查悬浮窗是否已存在
    if (document.getElementById('training-floating-window')) {
        return;
    }
    
    // 创建悬浮窗元素
    const floatingWindow = document.createElement('div');
    floatingWindow.id = 'training-floating-window';
    
    // 检查是否为深色模式
    const isDarkMode = document.body.classList.contains('dark-mode');
    const bgColor = isDarkMode ? '#333' : 'white';
    const borderColor = isDarkMode ? '#555' : '#ddd';
    const textColor = isDarkMode ? 'white' : '#333';
    const hintColor = isDarkMode ? '#aaa' : '#666';
    
    // 使用left和top代替bottom和right，避免拖动时的位置跳跃
    const initialLeft = window.innerWidth - 200; // 右侧20px
    const initialTop = window.innerHeight - 150; // 底部20px
    
    floatingWindow.style.cssText = `
        position: fixed;
        left: ${initialLeft}px;
        top: ${initialTop}px;
        background: ${bgColor};
        border: 1px solid ${borderColor};
        border-radius: 8px;
        padding: 15px;
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
        z-index: 10000;
        cursor: pointer;
        min-width: 150px;
        text-align: center;
        transition: all 0.3s ease;
        user-select: none;
    `;
    
    // 计算训练时长
    let elapsedTime = trainingState.elapsedTime || 0;
    const hours = Math.floor(elapsedTime / 3600000);
    const minutes = Math.floor((elapsedTime % 3600000) / 60000);
    const seconds = Math.floor((elapsedTime % 60000) / 1000);
    const formattedTime = `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;
    
    // 添加悬浮窗内容
    const isTimerRunning = trainingState.isTimerRunning;
    const timerControlText = isTimerRunning ? '⏸ 暂停' : '▶ 开始';
    const timerControlBgColor = isTimerRunning ? '#ffc107' : '#dc3545';
    const timerControlTextColor = isTimerRunning ? 'black' : 'white';
    
    floatingWindow.innerHTML = `
        <div style="font-weight: bold; margin-bottom: 8px; color: ${textColor};">训练进行中</div>
        <div id="floating-timer" style="font-size: 18px; font-weight: bold; color: ${textColor}; margin-bottom: 8px;">${formattedTime}</div>
        <button id="floating-timer-control" style="background: ${timerControlBgColor}; color: ${timerControlTextColor}; border: none; border-radius: 4px; padding: 5px 10px; font-size: 12px; cursor: pointer; margin-bottom: 8px;">${timerControlText}</button>
        <div id="return-to-training" style="margin-top: 8px; font-size: 12px; color: ${hintColor}; text-decoration: underline; cursor: pointer;">点击返回训练</div>
        <div style="position: absolute; top: 5px; right: 5px; font-size: 12px; color: ${hintColor}; cursor: move;">⋮⋮</div>
    `;
    
    // 添加点击事件，返回训练页面
    const returnToTrainingElement = floatingWindow.querySelector('#return-to-training');
    if (returnToTrainingElement) {
        returnToTrainingElement.addEventListener('click', function() {
            window.location.href = '/html/create-workout.html';
        });
    }
    
    // 添加暂停/开始按钮点击事件
    const floatingTimerControl = floatingWindow.querySelector('#floating-timer-control');
    if (floatingTimerControl) {
        floatingTimerControl.addEventListener('click', function(e) {
            // 阻止事件冒泡，避免触发拖动
            e.stopPropagation();
            
            // 切换计时器状态
            toggleTimerFromFloatingWindow();
        });
    }
    
    // 添加拖动功能
    makeFloatingWindowDraggable(floatingWindow);
    
    // 添加到页面
    document.body.appendChild(floatingWindow);
    
    // 如果训练正在进行，更新计时器
    if (trainingState.isTimerRunning) {
        updateFloatingWindowTimer();
    }
}

// 使悬浮窗可拖动
function makeFloatingWindowDraggable(element) {
    let isDragging = false;
    let offsetX = 0;
    let offsetY = 0;
    let elementRect = null;
    
    // 找到返回训练的元素
    const returnToTrainingElement = element.querySelector('#return-to-training');
    
    function startDrag(e) {
        // 如果点击的是返回训练元素或暂停/开始按钮，不开始拖动
        const floatingTimerControl = element.querySelector('#floating-timer-control');
        if (
            (returnToTrainingElement && (e.target === returnToTrainingElement || returnToTrainingElement.contains(e.target))) ||
            (floatingTimerControl && (e.target === floatingTimerControl || floatingTimerControl.contains(e.target)))
        ) {
            return;
        }
        
        // 阻止默认行为和冒泡
        e.preventDefault();
        e.stopPropagation();
        
        isDragging = true;
        elementRect = element.getBoundingClientRect();
        offsetX = e.clientX - elementRect.left;
        offsetY = e.clientY - elementRect.top;
        
        // 更改鼠标样式
        element.style.cursor = 'grabbing';
        document.body.style.userSelect = 'none';
        document.body.style.cursor = 'grabbing';
        
        // 添加全局事件监听器
        document.addEventListener('mousemove', drag);
        document.addEventListener('mouseup', stopDrag);
        // 防止鼠标离开窗口时拖动状态卡住
        document.addEventListener('mouseleave', stopDrag);
    }
    
    function drag(e) {
        if (!isDragging) return;
        
        // 阻止默认行为
        e.preventDefault();
        
        // 计算新位置
        const x = e.clientX - offsetX;
        const y = e.clientY - offsetY;
        
        // 限制在窗口内
        const maxX = window.innerWidth - element.offsetWidth;
        const maxY = window.innerHeight - element.offsetHeight;
        
        const clampedX = Math.max(0, Math.min(maxX, x));
        const clampedY = Math.max(0, Math.min(maxY, y));
        
        // 直接修改left和top属性，避免transform导致的位置错误
        element.style.left = `${clampedX}px`;
        element.style.top = `${clampedY}px`;
        element.style.bottom = 'auto';
        element.style.right = 'auto';
        // 确保transform为空
        element.style.transform = '';
    }
    
    function stopDrag() {
        if (!isDragging) return;
        
        isDragging = false;
        
        // 重置鼠标样式
        element.style.cursor = 'pointer';
        document.body.style.userSelect = '';
        document.body.style.cursor = '';
        
        // 移除全局事件监听器
        document.removeEventListener('mousemove', drag);
        document.removeEventListener('mouseup', stopDrag);
        document.removeEventListener('mouseleave', stopDrag);
        
        // 保存最终位置（如果需要）
        // 这里可以添加代码来保存位置到localStorage
    }
    
    // 为整个元素添加鼠标按下事件，开始拖动
    element.addEventListener('mousedown', startDrag);
    
    // 阻止默认的拖动行为
    element.addEventListener('dragstart', function(e) {
        e.preventDefault();
    });
    
    // 为返回训练元素添加鼠标按下事件，阻止拖动
    if (returnToTrainingElement) {
        returnToTrainingElement.addEventListener('mousedown', function(e) {
            e.stopPropagation();
        });
    }
    
    // 为整个元素添加点击事件，防止拖动时触发点击
    element.addEventListener('click', function(e) {
        if (isDragging) {
            e.preventDefault();
            e.stopPropagation();
        }
    });
}

// 更新悬浮窗计时器
function updateFloatingWindowTimer() {
    const floatingWindow = document.getElementById('training-floating-window');
    if (!floatingWindow) {
        return;
    }
    
    const floatingTimer = document.getElementById('floating-timer');
    if (!floatingTimer) {
        return;
    }
    
    // 获取训练状态
    const savedState = localStorage.getItem('trainingState');
    if (savedState) {
        try {
            const trainingState = JSON.parse(savedState);
            if (trainingState.isTrainingStarted) {
                let elapsedTime = 0;
                if (trainingState.isTimerRunning) {
                    // 计算当前时间
                    const now = Date.now();
                    const startTime = trainingState.startTime;
                    elapsedTime = now - startTime;
                } else {
                    // 使用保存的elapsedTime
                    elapsedTime = trainingState.elapsedTime || 0;
                }
                
                // 格式化时间
                const hours = Math.floor(elapsedTime / 3600000);
                const minutes = Math.floor((elapsedTime % 3600000) / 60000);
                const seconds = Math.floor((elapsedTime % 60000) / 1000);
                const formattedTime = `${hours.toString().padStart(2, '0')}:${minutes.toString().padStart(2, '0')}:${seconds.toString().padStart(2, '0')}`;
                
                floatingTimer.textContent = formattedTime;
                
                // 只有在计时器正在运行时才继续更新
                if (trainingState.isTimerRunning) {
                    setTimeout(updateFloatingWindowTimer, 1000);
                }
            }
        } catch (error) {
            console.error('更新悬浮窗计时器失败:', error);
        }
    }
}

// 从悬浮窗切换计时器状态
function toggleTimerFromFloatingWindow() {
    // 获取训练状态
    const savedState = localStorage.getItem('trainingState');
    if (!savedState) {
        return;
    }
    
    try {
        const trainingState = JSON.parse(savedState);
        if (trainingState.isTrainingStarted) {
            // 切换计时器状态
            const newIsTimerRunning = !trainingState.isTimerRunning;
            let newElapsedTime = trainingState.elapsedTime || 0;
            let newStartTime = trainingState.startTime || Date.now();
            
            if (newIsTimerRunning) {
                // 开始计时器
                newStartTime = Date.now() - newElapsedTime;
            } else {
                // 暂停计时器
                newElapsedTime = Date.now() - newStartTime;
            }
            
            // 更新训练状态
            trainingState.isTimerRunning = newIsTimerRunning;
            trainingState.elapsedTime = newElapsedTime;
            trainingState.startTime = newStartTime;
            
            // 保存到本地存储
            localStorage.setItem('trainingState', JSON.stringify(trainingState));
            
            // 更新悬浮窗按钮状态
            updateFloatingWindowTimerControl();
            
            // 如果计时器现在正在运行，重新启动计时器更新
            if (newIsTimerRunning) {
                updateFloatingWindowTimer();
            }
        }
    } catch (error) {
        console.error('切换计时器状态失败:', error);
    }
}

// 更新悬浮窗暂停/开始按钮状态
function updateFloatingWindowTimerControl() {
    const floatingWindow = document.getElementById('training-floating-window');
    if (!floatingWindow) {
        return;
    }
    
    const floatingTimerControl = document.getElementById('floating-timer-control');
    if (!floatingTimerControl) {
        return;
    }
    
    // 获取训练状态
    const savedState = localStorage.getItem('trainingState');
    if (savedState) {
        try {
            const trainingState = JSON.parse(savedState);
            if (trainingState.isTrainingStarted) {
                // 检查是否为深色模式
                const isDarkMode = document.body.classList.contains('dark-mode');
                
                // 更新按钮文本和样式
                if (trainingState.isTimerRunning) {
                    floatingTimerControl.textContent = '⏸ 暂停';
                    floatingTimerControl.style.background = '#ffc107';
                    floatingTimerControl.style.color = 'black';
                } else {
                    floatingTimerControl.textContent = '▶ 开始';
                    floatingTimerControl.style.background = '#dc3545';
                    floatingTimerControl.style.color = 'white';
                }
            }
        } catch (error) {
            console.error('更新悬浮窗按钮状态失败:', error);
        }
    }
}

// 修改循环天
async function editCycleDay(day) {
    try {
        // 获取当前具体计划
        const response = await API.getSpecificPlan();
        const plan = response.plan;
        
        if (!plan) {
            alert('请先创建具体计划！');
            return;
        }
        
        const cycleLength = plan.workout_days + plan.rest_days;
        const newDay = prompt('请输入今天是循环的第几天（1-' + cycleLength + '）：', day);
        
        if (newDay === null || newDay === '') {
            return;
        }
        
        const dayNum = parseInt(newDay);
        if (isNaN(dayNum) || dayNum < 1 || dayNum > cycleLength) {
            alert('请输入有效的天数（1-' + cycleLength + '）');
            return;
        }
        
        if (plan.cycle_day_data) {
            const cycleDayData = JSON.parse(plan.cycle_day_data);
            
            // 更新cycle_day_data中对应天的日期
            cycleDayData.forEach(dayData => {
                dayData.date = dayData.day === dayNum ? new Date().toISOString().split('T')[0] : dayData.date;
            });
            
            // 计算新的 cycle_start_date
            // 今天是循环的第 dayNum 天，所以 cycle_start_date 应该是往前推 (dayNum - 1) 天
            const today = new Date();
            const daysToSubtract = dayNum - 1;
            const newStartDate = new Date(today);
            newStartDate.setDate(today.getDate() - daysToSubtract);
            
            // 更新计划
            const planData = {
                name: plan.name,
                description: plan.description,
                workout_days: plan.workout_days,
                rest_days: plan.rest_days,
                cycle_day_data: JSON.stringify(cycleDayData),
                cycle_start_date: newStartDate.toISOString().split('T')[0]
            };
            
            await API.updateSpecificPlan(planData);
            alert('修改成功！');
            await calculateTodayStatus();
            await loadSpecificPlan();
        }
    } catch (error) {
        console.error('修改循环天失败:', error);
        alert('修改失败: ' + error.message);
    }
}

// 获取计划类型名称
function getPlanTypeName(type) {
    const typeNames = {
        'muscle_gain': '增肌计划',
        'fat_loss': '减脂计划',
        'health': '健康保持计划',
        'strength': '力量提升计划'
    };
    return typeNames[type] || '自定义计划';
}

// --- 主要计划表单相关函数 ---

// 显示主要计划表单
function showMainPlanForm() {
    const modal = document.getElementById('main-plan-modal');
    modal.classList.add('show');
}

// 隐藏主要计划表单
function hideMainPlanForm() {
    const modal = document.getElementById('main-plan-modal');
    modal.classList.remove('show');
    // 重置表单
    document.getElementById('main-plan-form').reset();
}

// 提交主要计划
async function submitMainPlan(event) {
    event.preventDefault();
    
    const form = event.target;
    const formData = new FormData(form);
    
    const weight = parseFloat(formData.get('current_weight'));
    const name = formData.get('name') || '未命名计划';
    
    const planData = {
        type: formData.get('type'),
        name: name,
        end_date: formData.get('end_date'),
        target_weight_change: parseFloat(formData.get('target_weight_change')),
        current_weight: weight,
        initial_weight: weight
    };
    
    try {
        // 尝试获取现有计划
        let response;
        try {
            const existingResponse = await API.getMainPlan();
            // 如果成功获取到计划，更新现有计划
            response = await API.updateMainPlan(planData);
        } catch (error) {
            // 如果计划不存在，创建新计划
            response = await API.createMainPlan(planData);
        }
        
        alert('主要计划保存成功');
        hideMainPlanForm();
        await loadMainPlan();
    } catch (error) {
        alert('保存失败: ' + error.message);
        console.error('保存主要计划失败:', error);
    }
}

// 删除主要计划
async function deleteMainPlan() {
    if (confirm('确定要删除主要计划吗？')) {
        try {
            // 调用API删除主要计划
            await API.deleteMainPlan();
            // 刷新页面
            await loadMainPlan();
            // 显示成功信息
            alert('主要计划已删除');
        } catch (error) {
            console.error('删除主要计划失败:', error);
            // 即使API请求失败，也要刷新页面，确保显示最新状态
            await loadMainPlan();
            // 显示错误信息
            alert('删除失败: ' + error.message);
        }
    }
}

// --- 具体计划表单相关函数 ---

// 显示具体计划表单
async function showSpecificPlanForm() {
    const modal = document.getElementById('specific-plan-modal');
    const modalTitle = document.getElementById('specific-plan-modal-title');
    
    // 先显示模态框
    modal.classList.add('show');
    
    // 尝试获取当前计划
    try {
        const response = await API.getSpecificPlan();
        const plan = response.plan;
        
        if (plan) {
            // 如果存在计划，填充表单数据
            document.getElementById('specific-plan-name').value = plan.name;
            document.getElementById('specific-plan-description').value = plan.description || '';
            const cycleDays = plan.workout_days + plan.rest_days;
            document.getElementById('specific-plan-cycle-days').value = cycleDays;
            modalTitle.textContent = '修改具体计划';
            
            // 生成选择框
            generateCycleDaySelects();
            
            // 如果有cycle_day_data，恢复每个循环天的选择
            if (plan.cycle_day_data) {
                try {
                    const cycleDayData = JSON.parse(plan.cycle_day_data);
                    cycleDayData.forEach(dayData => {
                        const day = dayData.day;
                        const type = dayData.type;
                        const part = dayData.part;
                        
                        // 找到对应的类别选择框
                        const categorySelect = document.querySelector(`.day-category-select[data-day="${day}"]`);
                        if (categorySelect) {
                            // 设置类别选择框的值
                            categorySelect.value = type;
                            
                            // 触发change事件以更新内容选项
                            categorySelect.dispatchEvent(new Event('change'));
                            
                            // 找到对应的内容选择框
                            const contentSelect = document.querySelector(`.day-type-select[data-day="${day}"]`);
                            if (contentSelect) {
                                // 设置内容选择框的值
                                contentSelect.value = part;
                                
                                // 触发change事件以更新隐藏字段
                                contentSelect.dispatchEvent(new Event('change'));
                                
                                // 如果是自定义类型，设置自定义输入框的值
                                if (part === '自定义') {
                                    const customInput = document.querySelector(`.custom-part-field[data-day="${day}"]`);
                                    if (customInput) {
                                        customInput.value = part;
                                    }
                                }
                            }
                        }
                    });
                } catch (error) {
                    console.error('解析cycle_day_data失败:', error);
                }
            }
        } else {
            // 如果不存在计划，重置表单
            document.getElementById('specific-plan-form').reset();
            document.getElementById('specific-plan-cycle-days').value = 3;
            modalTitle.textContent = '创建具体计划';
            
            // 生成选择框
            generateCycleDaySelects();
        }
    } catch (error) {
        // 如果获取计划失败，重置表单
        document.getElementById('specific-plan-form').reset();
        document.getElementById('specific-plan-cycle-days').value = 3;
        modalTitle.textContent = '创建具体计划';
        
        // 生成选择框
        generateCycleDaySelects();
    }
    
    // 添加循环天数输入框事件监听器
    const cycleDaysInput = document.getElementById('specific-plan-cycle-days');
    cycleDaysInput.addEventListener('input', generateCycleDaySelects);
}

// 隐藏具体计划表单
function hideSpecificPlanForm() {
    const modal = document.getElementById('specific-plan-modal');
    modal.classList.remove('show');
    
    // 清空循环天容器
    document.getElementById('cycle-days-container').innerHTML = '';
}

// 动态生成循环天选择框
function generateCycleDaySelects() {
    const cycleDays = parseInt(document.getElementById('specific-plan-cycle-days').value) || 0;
    const container = document.getElementById('cycle-days-container');
    
    // 保存现有数据
    const existingDayData = {};
    const existingSelects = document.querySelectorAll('.day-category-select');
    existingSelects.forEach(select => {
        const day = select.dataset.day;
        const category = select.value;
        const typeSelect = document.querySelector(`.day-type-select[data-day="${day}"]`);
        const type = typeSelect ? typeSelect.value : '胸部';
        const customInput = document.querySelector(`.custom-part-field[data-day="${day}"]`);
        const customValue = customInput ? customInput.value : '';
        existingDayData[day] = {
            category: category,
            type: type,
            customValue: customValue
        };
    });
    
    // 清空容器
    container.innerHTML = '';
    
    // 生成循环天选择框
    for (let i = 1; i <= cycleDays; i++) {
        const dayContainer = document.createElement('div');
        dayContainer.className = 'cycle-day-container';
        dayContainer.style.cssText = `
            display: flex; 
            align-items: center; 
            gap: 12px; 
            padding: 12px 15px; 
            background: white; 
            border: 1px solid #e0e0e0;
            border-radius: 8px; 
            box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05);
            transition: all 0.3s ease;
            width: 100%;
        `;
        
        // 获取当前天的数据，如果存在的话
        const dayData = existingDayData[i] || {
            category: 'training',
            type: '胸部',
            customValue: ''
        };
        
        dayContainer.innerHTML = `
            <div style="font-weight: 600; min-width: 50px; color: #2c3e50; font-size: 13px;">第 ${i} 天</div>
            <div>
                <select class="day-category-select" data-day="${i}" style="
                    width: 80px; 
                    padding: 8px 10px; 
                    border: 1px solid #ddd; 
                    border-radius: 5px; 
                    font-size: 13px;
                    font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
                    background-color: white;
                    cursor: pointer;
                    transition: all 0.3s ease;
                ">
                    <option value="training" ${dayData.category === 'training' ? 'selected' : ''}>训练日</option>
                    <option value="rest" ${dayData.category === 'rest' ? 'selected' : ''}>休息日</option>
                </select>
            </div>
            <div class="day-content-container">
                <select class="day-type-select" data-day="${i}" style="
                    width: 120px; 
                    padding: 8px 10px; 
                    border: 1px solid #ddd; 
                    border-radius: 5px; 
                    font-size: 13px;
                    font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
                    background-color: white;
                    cursor: pointer;
                    transition: all 0.3s ease;
                ">
                    <!-- 选项将在后续根据类别动态生成 -->
                </select>
            </div>
            <div class="custom-part-input" style="display: ${dayData.type === '自定义' ? 'block' : 'none'}; margin-left: 15px;">
                <input type="text" class="custom-part-field" data-day="${i}" placeholder="自定义内容" style="
                    width: 150px; 
                    padding: 8px 10px; 
                    border: 1px solid #ddd; 
                    border-radius: 5px; 
                    font-size: 13px;
                    font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
                    transition: all 0.3s ease;
                " value="${dayData.customValue}">
            </div>
            <input type="hidden" name="cycle_day_${i}_type" value="${dayData.category}">
            <input type="hidden" name="cycle_day_${i}_part" value="${dayData.type === '自定义' ? dayData.customValue : dayData.type}">
        `;
        
        // 添加悬停效果
        dayContainer.addEventListener('mouseenter', function() {
            this.style.boxShadow = '0 4px 12px rgba(0, 0, 0, 0.1)';
            this.style.borderColor = '#3498db';
        });
        
        dayContainer.addEventListener('mouseleave', function() {
            this.style.boxShadow = '0 2px 5px rgba(0, 0, 0, 0.05)';
            this.style.borderColor = '#e0e0e0';
        });
        
        container.appendChild(dayContainer);
        
        // 根据类别更新内容选择框的选项
        const categorySelect = dayContainer.querySelector('.day-category-select');
        const contentSelect = dayContainer.querySelector('.day-type-select');
        const customInputContainer = dayContainer.querySelector('.custom-part-input');
        
        if (dayData.category === 'training') {
            // 训练日选项
            contentSelect.innerHTML = `
                <option value="胸部" ${dayData.type === '胸部' ? 'selected' : ''}>胸部</option>
                <option value="背部" ${dayData.type === '背部' ? 'selected' : ''}>背部</option>
                <option value="腿部" ${dayData.type === '腿部' ? 'selected' : ''}>腿部</option>
                <option value="肩部" ${dayData.type === '肩部' ? 'selected' : ''}>肩部</option>
                <option value="手臂" ${dayData.type === '手臂' ? 'selected' : ''}>手臂</option>
                <option value="核心" ${dayData.type === '核心' ? 'selected' : ''}>核心</option>
                <option value="自定义" ${dayData.type === '自定义' ? 'selected' : ''}>自定义</option>
            `;
        } else {
            // 休息日选项
            contentSelect.innerHTML = `
                <option value="休息" ${dayData.type === '休息' ? 'selected' : ''}>休息</option>
                <option value="拉伸" ${dayData.type === '拉伸' ? 'selected' : ''}>拉伸</option>
                <option value="瑜伽" ${dayData.type === '瑜伽' ? 'selected' : ''}>瑜伽</option>
                <option value="有氧" ${dayData.type === '有氧' ? 'selected' : ''}>有氧</option>
                <option value="自定义" ${dayData.type === '自定义' ? 'selected' : ''}>自定义</option>
            `;
        }
        
        // 根据类型显示/隐藏自定义输入框
        if (dayData.type === '自定义') {
            customInputContainer.style.display = 'block';
        } else {
            customInputContainer.style.display = 'none';
        }
    }
    
    // 添加事件监听器到所有生成的选择框
    addDayTypeSelectListeners();
}

// 添加日期类型选择框的事件监听器
function addDayTypeSelectListeners() {
    const dayCategorySelects = document.querySelectorAll('.day-category-select');
    dayCategorySelects.forEach(select => {
        select.addEventListener('change', handleDayCategorySelectChange);
        
        // 添加焦点效果
        select.addEventListener('focus', function() {
            this.style.borderColor = '#3498db';
            this.style.boxShadow = '0 0 0 2px rgba(52, 152, 219, 0.1)';
        });
        
        select.addEventListener('blur', function() {
            this.style.borderColor = '#ddd';
            this.style.boxShadow = 'none';
        });
    });
    
    const dayTypeSelects = document.querySelectorAll('.day-type-select');
    dayTypeSelects.forEach(select => {
        select.addEventListener('change', handleDayTypeSelectChange);
        
        // 添加焦点效果
        select.addEventListener('focus', function() {
            this.style.borderColor = '#3498db';
            this.style.boxShadow = '0 0 0 2px rgba(52, 152, 219, 0.1)';
        });
        
        select.addEventListener('blur', function() {
            this.style.borderColor = '#ddd';
            this.style.boxShadow = 'none';
        });
    });
    
    // 添加自定义输入框事件监听器
    const customPartFields = document.querySelectorAll('.custom-part-field');
    customPartFields.forEach(field => {
        field.addEventListener('input', handleCustomPartInput);
        
        // 添加焦点效果
        field.addEventListener('focus', function() {
            this.style.borderColor = '#3498db';
            this.style.boxShadow = '0 0 0 2px rgba(52, 152, 219, 0.1)';
        });
        
        field.addEventListener('blur', function() {
            this.style.borderColor = '#ddd';
            this.style.boxShadow = 'none';
        });
    });
}

// 处理日期类别选择框变化事件
function handleDayCategorySelectChange(event) {
    const select = event.target;
    const day = select.dataset.day;
    const category = select.value;
    
    // 找到对应的内容选择框
    const dayContainer = select.closest('.cycle-day-container');
    const contentSelect = dayContainer.querySelector('.day-type-select');
    const customInputContainer = dayContainer.querySelector('.custom-part-input');
    
    // 根据类别更新选项
    if (category === 'training') {
        // 训练日选项
        contentSelect.innerHTML = `
            <option value="胸部" selected>胸部</option>
            <option value="背部">背部</option>
            <option value="腿部">腿部</option>
            <option value="肩部">肩部</option>
            <option value="手臂">手臂</option>
            <option value="核心">核心</option>
            <option value="自定义">自定义</option>
        `;
    } else {
        // 休息日选项
        contentSelect.innerHTML = `
            <option value="休息" selected>休息</option>
            <option value="拉伸">拉伸</option>
            <option value="瑜伽">瑜伽</option>
            <option value="有氧">有氧</option>
            <option value="自定义">自定义</option>
        `;
    }
    
    // 隐藏自定义输入框
    customInputContainer.style.display = 'none';
    
    // 更新隐藏字段
    const typeHiddenField = dayContainer.querySelector(`[name="cycle_day_${day}_type"]`);
    const partHiddenField = dayContainer.querySelector(`[name="cycle_day_${day}_part"]`);
    
    typeHiddenField.value = category;
    partHiddenField.value = contentSelect.value;
}

// 处理日期类型选择框变化事件
function handleDayTypeSelectChange(event) {
    const select = event.target;
    const day = select.dataset.day;
    const part = select.value;
    
    // 显示/隐藏自定义输入框
    const dayContainer = select.closest('.cycle-day-container');
    const customInputContainer = dayContainer.querySelector('.custom-part-input');
    const customInput = dayContainer.querySelector('.custom-part-field');
    
    if (part === '自定义') {
        customInputContainer.style.display = 'flex';
        customInput.focus();
    } else {
        customInputContainer.style.display = 'none';
    }
    
    // 更新隐藏字段
    const typeHiddenField = dayContainer.querySelector(`[name="cycle_day_${day}_type"]`);
    const partHiddenField = dayContainer.querySelector(`[name="cycle_day_${day}_part"]`);
    
    // 从day-category-select获取类别
    const categorySelect = dayContainer.querySelector('.day-category-select');
    if (categorySelect) {
        typeHiddenField.value = categorySelect.value;
    }
    partHiddenField.value = part;
}

// 处理自定义输入框输入事件
function handleCustomPartInput(event) {
    const field = event.target;
    const day = field.dataset.day;
    const value = field.value;
    
    // 更新对应的隐藏字段
    const dayContainer = field.closest('.cycle-day-container');
    const partHiddenField = dayContainer.querySelector(`[name="cycle_day_${day}_part"]`);
    partHiddenField.value = value;
}

// 提交具体计划
async function submitSpecificPlan(event) {
    event.preventDefault();
    
    const form = event.target;
    const formData = new FormData(form);
    
    const cycleDays = parseInt(document.getElementById('specific-plan-cycle-days').value) || 0;
    
    // 收集循环天数据
    const cycleDayData = [];
    let trainingDays = 0;
    let restDays = 0;
    
    for (let i = 1; i <= cycleDays; i++) {
        const dayType = formData.get(`cycle_day_${i}_type`);
        const dayPart = formData.get(`cycle_day_${i}_part`);
        
        cycleDayData.push({
            day: i,
            type: dayType,
            part: dayPart
        });
        
        // 统计训练日和休息日数量
        if (dayType === 'training') {
            trainingDays++;
        } else if (dayType === 'rest') {
            restDays++;
        }
    }
    
    // 确保所有必填字段都有有效值
    const validTrainingDays = Math.max(1, trainingDays); // 至少1个训练日
    const validRestDays = Math.max(1, restDays); // 至少1个休息日（后端要求）
    
    // 构建兼容后端的计划数据
    const name = formData.get('name') || '未命名计划';
    const description = formData.get('description') || '';
    
    // 尝试获取现有计划
    let existingPlan = null;
    try {
        const existingResponse = await API.getSpecificPlan();
        existingPlan = existingResponse.plan;
    } catch (error) {
        // 计划不存在，创建新计划
    }
    
    const planData = {
        name: name,
        description: description,
        workout_days: validTrainingDays,
        rest_days: validRestDays,
        cycle_day_data: JSON.stringify(cycleDayData)
    };
    
    // 处理起始日期
    if (!existingPlan) {
        planData.cycle_start_date = new Date().toISOString().split('T')[0];
    } else if (!existingPlan.cycle_start_date) {
        planData.cycle_start_date = new Date().toISOString().split('T')[0];
    } else {
        planData.cycle_start_date = new Date(existingPlan.cycle_start_date).toISOString().split('T')[0];
    }
    
    try {
        // 尝试获取现有计划
        let response;
        try {
            const existingResponse = await API.getSpecificPlan();
            // 如果成功获取到计划，更新现有计划
            response = await API.updateSpecificPlan(planData);
        } catch (error) {
            // 如果计划不存在，创建新计划
            response = await API.createSpecificPlan(planData);
        }
        
        alert('具体计划保存成功');
        hideSpecificPlanForm();
        await loadSpecificPlan();
        await calculateTodayStatus();
    } catch (error) {
        alert('保存失败: ' + error.message);
        console.error('保存具体计划失败:', error);
    }
}

// 删除具体计划
async function deleteSpecificPlan() {
    if (confirm('确定要删除具体计划吗？')) {
        try {
            // 调用API删除具体计划
            await API.deleteSpecificPlan();
            // 刷新页面
            await loadSpecificPlan();
            await calculateTodayStatus();
            // 显示成功信息
            alert('具体计划已删除');
        } catch (error) {
            console.error('删除具体计划失败:', error);
            // 即使API请求失败，也要刷新页面，确保显示最新状态
            await loadSpecificPlan();
            await calculateTodayStatus();
            // 显示错误信息
            alert('删除失败: ' + error.message);
        }
    }
}

// 全局变量，存储当前计划数据
let currentMainPlan = null;

// 显示更新当前状态表单
function showUpdateStatusForm(plan) {
    currentMainPlan = plan;
    // 填充当前体重
    document.getElementById('update-current-weight').value = plan.current_weight;
    // 显示模态框
    const modal = document.getElementById('update-status-modal');
    modal.classList.add('show');
}

// 隐藏更新当前状态表单
function hideUpdateStatusForm() {
    currentMainPlan = null;
    // 隐藏模态框
    const modal = document.getElementById('update-status-modal');
    modal.classList.remove('show');
    // 重置表单
    document.getElementById('update-status-form').reset();
}

// 显示调整计划目标表单
function showAdjustPlanForm(plan) {
    currentMainPlan = plan;
    // 填充结束日期和目标体重变化
    document.getElementById('adjust-end-date').value = new Date(plan.end_date).toISOString().split('T')[0];
    document.getElementById('adjust-target-change').value = plan.target_weight_change;
    // 显示模态框
    const modal = document.getElementById('adjust-plan-modal');
    modal.classList.add('show');
}

// 隐藏调整计划目标表单
function hideAdjustPlanForm() {
    currentMainPlan = null;
    // 隐藏模态框
    const modal = document.getElementById('adjust-plan-modal');
    modal.classList.remove('show');
    // 重置表单
    document.getElementById('adjust-plan-form').reset();
}

// 提交更新当前状态表单
async function submitUpdateStatusForm(event) {
    event.preventDefault();
    
    if (!currentMainPlan) {
        alert('计划数据丢失，请重试');
        return;
    }
    
    const form = event.target;
    const formData = new FormData(form);
    
    // 获取当前体重
    const currentWeight = parseFloat(formData.get('current_weight'));
    
    // 构建计划数据
    const planData = {
        type: currentMainPlan.type,
        name: currentMainPlan.name,
        description: currentMainPlan.description,
        end_date: new Date(currentMainPlan.end_date).toISOString().split('T')[0],
        target_weight_change: currentMainPlan.target_weight_change,
        current_weight: currentWeight,
        initial_weight: currentMainPlan.initial_weight
    };
    
    try {
        // 更新计划
        await API.updateMainPlan(planData);
        // 隐藏表单
        hideUpdateStatusForm();
        // 刷新计划数据
        await loadMainPlan();
        // 显示成功信息
        alert('当前状态更新成功');
    } catch (error) {
        console.error('更新当前状态失败:', error);
        alert('更新当前状态失败: ' + error.message);
    }
}

// 提交调整计划目标表单
async function submitAdjustPlanForm(event) {
    event.preventDefault();
    
    if (!currentMainPlan) {
        alert('计划数据丢失，请重试');
        return;
    }
    
    const form = event.target;
    const formData = new FormData(form);
    
    // 获取结束日期和目标体重变化
    const endDate = formData.get('end_date');
    const targetWeightChange = parseFloat(formData.get('target_weight_change'));
    
    // 构建计划数据
    const planData = {
        type: currentMainPlan.type,
        name: currentMainPlan.name,
        description: currentMainPlan.description,
        end_date: endDate,
        target_weight_change: targetWeightChange,
        current_weight: currentMainPlan.current_weight,
        initial_weight: currentMainPlan.initial_weight
    };
    
    try {
        // 更新计划
        await API.updateMainPlan(planData);
        // 隐藏表单
        hideAdjustPlanForm();
        // 刷新计划数据
        await loadMainPlan();
        // 显示成功信息
        alert('计划目标调整成功');
    } catch (error) {
        console.error('调整计划目标失败:', error);
        alert('调整计划目标失败: ' + error.message);
    }
}

// 绑定表单提交事件
document.addEventListener('DOMContentLoaded', function() {
    const mainPlanForm = document.getElementById('main-plan-form');
    if (mainPlanForm) {
        mainPlanForm.addEventListener('submit', submitMainPlan);
    }
    
    const specificPlanForm = document.getElementById('specific-plan-form');
    if (specificPlanForm) {
        specificPlanForm.addEventListener('submit', submitSpecificPlan);
    }
    
    const updateStatusForm = document.getElementById('update-status-form');
    if (updateStatusForm) {
        updateStatusForm.addEventListener('submit', submitUpdateStatusForm);
    }
    
    const adjustPlanForm = document.getElementById('adjust-plan-form');
    if (adjustPlanForm) {
        adjustPlanForm.addEventListener('submit', submitAdjustPlanForm);
    }
    
    // 点击模态框外部关闭
    window.addEventListener('click', function(event) {
        const mainModal = document.getElementById('main-plan-modal');
        const specificModal = document.getElementById('specific-plan-modal');
        const updateStatusModal = document.getElementById('update-status-modal');
        const adjustPlanModal = document.getElementById('adjust-plan-modal');
        
        if (event.target === mainModal) {
            hideMainPlanForm();
        } else if (event.target === specificModal) {
            hideSpecificPlanForm();
        } else if (event.target === updateStatusModal) {
            hideUpdateStatusForm();
        } else if (event.target === adjustPlanModal) {
            hideAdjustPlanForm();
        }
    });
});

// 动作库函数
async function loadExercises() {
    const container = document.getElementById('exercises-section');
    UI.showLoading('exercises-section');

    try {
        // 获取所有动作，包括自定义动作
        const response = await API.getExercises();
        const exercises = response.exercises || [];

        // 渲染动作库页面，包含搜索、筛选和自定义动作功能
        container.innerHTML = `
            <div class="section-header">
                <h3>动作库</h3>
                <div class="exercise-controls">
                    <div class="search-bar">
                        <input type="text" id="exercise-search" placeholder="搜索动作..." oninput="filterExercises()">
                        <button class="btn btn-sm" onclick="filterExercises()">搜索</button>
                    </div>
                    <div class="filter-controls">
                        <select id="exercise-category" onchange="filterExercises()">
                            <option value="all">所有分类</option>
                            <option value="胸部">胸部</option>
                            <option value="背部">背部</option>
                            <option value="腿部">腿部</option>
                            <option value="肩部">肩部</option>
                            <option value="手臂">手臂</option>
                            <option value="核心">核心</option>
                            <option value="有氧">有氧</option>
                        </select>
                        <select id="exercise-difficulty" onchange="filterExercises()">
                            <option value="all">所有难度</option>
                            <option value="初级">初级</option>
                            <option value="中级">中级</option>
                            <option value="高级">高级</option>
                        </select>
                        <button class="btn" onclick="showCreateCustomExerciseForm()">创建自定义动作</button>
                    </div>
                </div>
            </div>
            
            <!-- 创建自定义动作表单 -->
            <div id="create-custom-exercise-form" class="form-container" style="display: none; margin: 20px 0;">
                <h4>创建新自定义动作</h4>
                <div class="form-row">
                    <div class="form-group">
                        <label for="custom-exercise-name">动作名称</label>
                        <input type="text" id="custom-exercise-name" placeholder="例如：哑铃飞鸟">
                    </div>
                    <div class="form-group">
                        <label for="custom-exercise-category">分类</label>
                        <select id="custom-exercise-category">
                            <option value="胸部">胸部</option>
                            <option value="背部">背部</option>
                            <option value="腿部">腿部</option>
                            <option value="肩部">肩部</option>
                            <option value="手臂">手臂</option>
                            <option value="核心">核心</option>
                            <option value="有氧">有氧</option>
                        </select>
                    </div>
                </div>
                
                <div class="form-row">
                    <div class="form-group">
                        <label for="custom-exercise-muscle-group">肌肉群</label>
                        <input type="text" id="custom-exercise-muscle-group" placeholder="例如：胸大肌">
                    </div>
                    <div class="form-group">
                        <label for="custom-exercise-difficulty">难度</label>
                        <select id="custom-exercise-difficulty">
                            <option value="初级">初级</option>
                            <option value="中级">中级</option>
                            <option value="高级">高级</option>
                        </select>
                    </div>
                </div>
                
                <div class="form-group">
                    <label for="custom-exercise-description">描述</label>
                    <textarea id="custom-exercise-description" rows="3" placeholder="描述这个动作的执行方法..."></textarea>
                </div>
                
                <div class="form-actions">
                    <button class="btn btn-secondary" onclick="hideCreateCustomExerciseForm()">取消</button>
                    <button class="btn" onclick="saveCustomExercise()">保存动作</button>
                </div>
            </div>
            
            <div id="exercises-grid" class="exercises-grid">
                ${renderExercises(exercises)}
            </div>
        `;
    } catch (error) {
        container.innerHTML = '<div class="empty-state"><h3>加载动作库失败</h3><p>请稍后再试。</p></div>';
        console.error('加载动作库失败:', error);
    }
}

// 渲染动作列表
function renderExercises(exercises) {
    if (exercises.length === 0) {
        return '<div class="empty-state"><h3>没有找到匹配的动作</h3><p>请尝试调整搜索条件。</p></div>';
    }
    
    return exercises.map(exercise => {
        // 检查是否为自定义动作
        const isCustom = exercise.is_custom || false;
        
        // 将英文分类和难度转换为中文
        const reverseCategoryMap = {
            'chest': '胸部',
            'back': '背部',
            'legs': '腿部',
            'shoulders': '肩部',
            'arms': '手臂',
            'core': '核心',
            'cardio': '有氧'
        };
        
        const reverseDifficultyMap = {
            'beginner': '初级',
            'intermediate': '中级',
            'advanced': '高级'
        };
        
        const displayCategory = reverseCategoryMap[exercise.category] || exercise.category;
        const displayDifficulty = reverseDifficultyMap[exercise.difficulty] || exercise.difficulty;
        
        // 为自定义动作添加编辑和删除按钮
        const customActions = isCustom ? `
            <button class="btn btn-sm btn-secondary" onclick="editCustomExercise(${exercise.id})">编辑</button>
            <button class="btn btn-sm btn-danger" onclick="deleteCustomExercise(${exercise.id})">删除</button>
        ` : '';
        
        return `
            <div class="exercise-card">
                <div class="exercise-header">
                    <h4>${exercise.name}</h4>
                    <div style="display: flex; gap: 10px;">
                            <span class="exercise-badge ${displayDifficulty}">${displayDifficulty}</span>
                            ${isCustom ? '<span class="exercise-badge custom">自定义</span>' : ''}
                        </div>
                </div>
                ${exercise.image_url ? `
                    <div class="exercise-image" style="margin: 15px 0; text-align: center;">
                        ${exercise.image_url.toLowerCase().endsWith('.webm') ? `
                            <video controls style="max-width: 100%; max-height: 200px; border-radius: 8px; object-fit: contain;">
                                <source src="${exercise.image_url.startsWith('http') ? exercise.image_url : '/html/images/' + exercise.image_url}" type="video/webm">
                                您的浏览器不支持视频播放。
                            </video>
                        ` : `
                            <img src="${exercise.image_url.startsWith('http') ? exercise.image_url : '/html/images/' + exercise.image_url}" alt="${exercise.name}" style="max-width: 100%; max-height: 200px; border-radius: 8px; object-fit: contain;">
                        `}
                    </div>
                ` : ''}
                <p class="exercise-description">${exercise.description || '无描述'}</p>
                <div class="exercise-meta">
                    <span class="meta-item category">
                        <i class="fas fa-tag"></i> ${displayCategory}
                    </span>
                    <span class="meta-item muscle-group">
                        <i class="fas fa-muscle"></i> ${exercise.muscle_group}
                    </span>
                    ${exercise.image_url ? `<span class="meta-item has-image"><i class="fas fa-image"></i> 有图片</span>` : ''}
                </div>
                <div class="exercise-actions">
                    <button class="btn btn-sm" onclick="viewExerciseDetails(${exercise.id})">查看详情</button>
                    ${customActions}
                </div>
            </div>
        `;
    }).join('');
}

// 筛选动作
function filterExercises() {
    // 获取搜索和筛选条件
    const searchTerm = document.getElementById('exercise-search').value.toLowerCase();
    const categoryFilter = document.getElementById('exercise-category').value;
    const difficultyFilter = document.getElementById('exercise-difficulty').value;
    
    // 将中文分类和难度转换为英文，以便与服务器返回的数据匹配
    const categoryMap = {
        '胸部': 'chest',
        '背部': 'back',
        '腿部': 'legs',
        '肩部': 'shoulders',
        '手臂': 'arms',
        '核心': 'core',
        '有氧': 'cardio'
    };
    
    const difficultyMap = {
        '初级': 'beginner',
        '中级': 'intermediate',
        '高级': 'advanced'
    };
    
    // 转换筛选条件
    const englishCategoryFilter = categoryMap[categoryFilter] || categoryFilter;
    const englishDifficultyFilter = difficultyMap[difficultyFilter] || difficultyFilter;
    
    // 从API重新获取所有动作
    API.getExercises().then(response => {
        let exercises = response.exercises || [];
        
        // 应用筛选条件
        exercises = exercises.filter(exercise => {
            // 搜索条件
            const matchesSearch = exercise.name.toLowerCase().includes(searchTerm) || 
                                  exercise.description.toLowerCase().includes(searchTerm) ||
                                  exercise.muscle_group.toLowerCase().includes(searchTerm);
            
            // 分类筛选
            const matchesCategory = englishCategoryFilter === 'all' || exercise.category === englishCategoryFilter;
            
            // 难度筛选
            const matchesDifficulty = englishDifficultyFilter === 'all' || exercise.difficulty === englishDifficultyFilter;
            
            return matchesSearch && matchesCategory && matchesDifficulty;
        });
        
        // 更新动作列表
        const exercisesGrid = document.getElementById('exercises-grid');
        exercisesGrid.innerHTML = renderExercises(exercises);
    }).catch(error => {
        console.error('筛选动作失败:', error);
        const exercisesGrid = document.getElementById('exercises-grid');
        exercisesGrid.innerHTML = '<div class="empty-state"><h3>筛选失败</h3><p>请稍后再试。</p></div>';
    });
}

// 显示创建自定义动作表单
function showCreateCustomExerciseForm() {
    const form = document.getElementById('create-custom-exercise-form');
    if (form) {
        form.style.display = 'block';
    }
}

// 隐藏创建自定义动作表单
function hideCreateCustomExerciseForm() {
    const formContainer = document.getElementById('create-custom-exercise-form');
    if (formContainer) {
        formContainer.style.display = 'none';
        // 清除exerciseId
        delete formContainer.dataset.exerciseId;
        
        // 重置表单标题
        const formHeader = formContainer.querySelector('h4');
        if (formHeader) {
            formHeader.textContent = '创建新自定义动作';
        }
        
        // 手动重置表单字段
        const inputs = formContainer.querySelectorAll('input, select, textarea');
        inputs.forEach(input => {
            switch (input.type) {
                case 'text':
                case 'textarea':
                    input.value = '';
                    break;
                case 'select':
                    input.selectedIndex = 0;
                    break;
                default:
                    break;
            }
        });
    }
}

// 保存自定义动作
async function saveCustomExercise() {
    try {
        // 获取表单数据
        const name = document.getElementById('custom-exercise-name').value;
        const category = document.getElementById('custom-exercise-category').value;
        const muscleGroup = document.getElementById('custom-exercise-muscle-group').value;
        const difficulty = document.getElementById('custom-exercise-difficulty').value;
        const description = document.getElementById('custom-exercise-description').value;
        
        // 验证表单数据
        if (!name) {
            alert('请填写动作名称');
            return;
        }
        
        if (!muscleGroup) {
            alert('请填写肌肉群');
            return;
        }
        
        // 将中文分类和难度转换为英文
        const categoryMap = {
            '胸部': 'chest',
            '背部': 'back',
            '腿部': 'legs',
            '肩部': 'shoulders',
            '手臂': 'arms',
            '核心': 'core',
            '有氧': 'cardio'
        };
        
        const difficultyMap = {
            '初级': 'beginner',
            '中级': 'intermediate',
            '高级': 'advanced'
        };
        
        // 创建动作数据
        const exerciseData = {
            name: name,
            category: categoryMap[category] || category,
            muscle_group: muscleGroup,
            difficulty: difficultyMap[difficulty] || difficulty,
            description: description,
            is_custom: true
        };
        
        // 检查是否是更新操作
        const form = document.getElementById('create-custom-exercise-form');
        const exerciseId = form ? form.dataset.exerciseId : null;
        
        if (exerciseId) {
            // 更新操作
            await API.updateExercise(exerciseId, exerciseData);
            alert('自定义动作更新成功！');
            
            // 清除exerciseId
            delete form.dataset.exerciseId;
        } else {
            // 创建操作
            await API.createExercise(exerciseData);
            alert('自定义动作创建成功！');
        }
        
        hideCreateCustomExerciseForm();
        
        // 刷新动作列表
        loadExercises();
    } catch (error) {
        console.error('保存自定义动作失败:', error);
        alert('保存自定义动作失败: ' + (error.message || '未知错误'));
    }
}

// 编辑自定义动作
async function editCustomExercise(id) {
    try {
        // 获取动作详情
        const response = await API.getExerciseByID(id);
        const exercise = response.exercise;
        
        if (!exercise) {
            alert('动作不存在');
            return;
        }
        
        // 将英文分类和难度转换为中文
        const reverseCategoryMap = {
            'chest': '胸部',
            'back': '背部',
            'legs': '腿部',
            'shoulders': '肩部',
            'arms': '手臂',
            'core': '核心',
            'cardio': '有氧'
        };
        
        const reverseDifficultyMap = {
            'beginner': '初级',
            'intermediate': '中级',
            'advanced': '高级'
        };
        
        // 填充模态框表单数据
        document.getElementById('edit-exercise-id').value = id;
        document.getElementById('edit-exercise-name').value = exercise.name;
        document.getElementById('edit-exercise-category').value = reverseCategoryMap[exercise.category] || exercise.category;
        document.getElementById('edit-exercise-muscle-group').value = exercise.muscle_group;
        document.getElementById('edit-exercise-difficulty').value = reverseDifficultyMap[exercise.difficulty] || exercise.difficulty;
        document.getElementById('edit-exercise-description').value = exercise.description;
        
        // 显示编辑模态框
        const modal = document.getElementById('edit-exercise-modal');
        modal.classList.add('show');
        
        // 禁止背景滚动
        document.body.style.overflow = 'hidden';
    } catch (error) {
        console.error('编辑自定义动作失败:', error);
        alert('编辑自定义动作失败: ' + (error.message || '未知错误'));
    }
}

// 关闭编辑自定义动作模态框
function closeEditExerciseModal() {
    const modal = document.getElementById('edit-exercise-modal');
    modal.classList.remove('show');
    
    // 恢复背景滚动
    document.body.style.overflow = '';
}

// 保存编辑后的自定义动作
async function saveEditedExercise() {
    try {
        // 获取表单数据
        const id = document.getElementById('edit-exercise-id').value;
        const name = document.getElementById('edit-exercise-name').value;
        const category = document.getElementById('edit-exercise-category').value;
        const muscleGroup = document.getElementById('edit-exercise-muscle-group').value;
        const difficulty = document.getElementById('edit-exercise-difficulty').value;
        const description = document.getElementById('edit-exercise-description').value;
        
        // 验证表单数据
        if (!name) {
            alert('请填写动作名称');
            return;
        }
        
        if (!muscleGroup) {
            alert('请填写肌肉群');
            return;
        }
        
        // 将中文分类和难度转换为英文
        const categoryMap = {
            '胸部': 'chest',
            '背部': 'back',
            '腿部': 'legs',
            '肩部': 'shoulders',
            '手臂': 'arms',
            '核心': 'core',
            '有氧': 'cardio'
        };
        
        const difficultyMap = {
            '初级': 'beginner',
            '中级': 'intermediate',
            '高级': 'advanced'
        };
        
        // 创建动作数据
        const exerciseData = {
            name: name,
            category: categoryMap[category] || category,
            muscle_group: muscleGroup,
            difficulty: difficultyMap[difficulty] || difficulty,
            description: description,
            is_custom: true
        };
        
        // 更新动作
        await API.updateExercise(id, exerciseData);
        alert('自定义动作更新成功！');
        
        // 关闭模态框
        closeEditExerciseModal();
        
        // 刷新动作列表
        loadExercises();
    } catch (error) {
        console.error('保存自定义动作失败:', error);
        alert('保存自定义动作失败: ' + (error.message || '未知错误'));
    }
}

// 删除自定义动作
async function deleteCustomExercise(id) {
    try {
        if (confirm('确定要删除这个自定义动作吗？')) {
            await API.deleteExercise(id);
            alert('自定义动作已成功删除！');
            
            // 刷新动作列表
            loadExercises();
        }
    } catch (error) {
        console.error('删除自定义动作失败:', error);
        alert('删除自定义动作失败: ' + (error.message || '未知错误'));
    }
}

// 查看动作详情
function viewExerciseDetails(id) {
    API.getExerciseByID(id).then(response => {
        const exercise = response.exercise;
        if (exercise) {
            // 英文到中文的映射
            const categoryMap = {
                'chest': '胸部',
                'back': '背部',
                'legs': '腿部',
                'shoulders': '肩部',
                'arms': '手臂',
                'core': '核心',
                'cardio': '有氧'
            };
            
            const difficultyMap = {
                'beginner': '初级',
                'intermediate': '中级',
                'advanced': '高级'
            };
            
            const displayCategory = categoryMap[exercise.category] || exercise.category;
            const displayDifficulty = difficultyMap[exercise.difficulty] || exercise.difficulty;
            
            // 显示模态框
            const modal = document.getElementById('exercise-modal');
            const modalTitle = document.getElementById('modal-title');
            const modalBody = document.getElementById('modal-body');
            
            // 设置模态框标题
            modalTitle.textContent = exercise.name;
            
            // 填充模态框内容
            modalBody.innerHTML = `
                <div class="exercise-detail">
                    <div class="exercise-detail-header">
                        <h2 class="exercise-detail-title">${exercise.name}</h2>
                        <div class="exercise-detail-badges">
                            <span class="exercise-detail-badge ${displayDifficulty}">${displayDifficulty}</span>
                        </div>
                    </div>
                    
                    ${exercise.image_url ? `
                        <div class="exercise-detail-image" style="margin: 20px 0; text-align: center;">
                            ${exercise.image_url.toLowerCase().endsWith('.webm') ? `
                                <video controls style="max-width: 100%; max-height: 300px; border-radius: 12px; object-fit: contain;">
                                    <source src="${exercise.image_url.startsWith('http') ? exercise.image_url : '/html/images/' + exercise.image_url}" type="video/webm">
                                    您的浏览器不支持视频播放。
                                </video>
                            ` : `
                                <img src="${exercise.image_url.startsWith('http') ? exercise.image_url : '/html/images/' + exercise.image_url}" alt="${exercise.name}" style="max-width: 100%; max-height: 300px; border-radius: 12px; object-fit: contain;">
                            `}
                        </div>
                    ` : ''}
                    
                    <div class="exercise-detail-info">
                        <div class="info-item">
                            <span class="info-label">分类</span>
                            <span class="info-value">${displayCategory}</span>
                        </div>
                        <div class="info-item">
                            <span class="info-label">肌肉群</span>
                            <span class="info-value">${exercise.muscle_group}</span>
                        </div>
                        <div class="info-item">
                            <span class="info-label">难度</span>
                            <span class="info-value">${displayDifficulty}</span>
                        </div>
                        ${exercise.equipment ? `
                        <div class="info-item">
                            <span class="info-label">器材</span>
                            <span class="info-value">${exercise.equipment}</span>
                        </div>
                        ` : ''}
                    </div>
                    
                    <div class="exercise-detail-description">
                        <h4>动作描述</h4>
                        <p>${exercise.description || '暂无描述'}</p>
                    </div>
                    
                    ${exercise.instructions ? `
                    <div class="exercise-detail-description">
                        <h4>动作步骤</h4>
                        <p>${exercise.instructions}</p>
                    </div>
                    ` : ''}
                    
                    ${exercise.tips ? `
                    <div class="exercise-detail-description">
                        <h4>注意事项</h4>
                        <p>${exercise.tips}</p>
                    </div>
                    ` : ''}
                </div>
            `;
            
            // 显示模态框
            modal.classList.add('show');
            
            // 阻止背景滚动
            document.body.style.overflow = 'hidden';
        }
    }).catch(error => {
        console.error('获取动作详情失败:', error);
        alert('获取动作详情失败，请稍后再试。');
    });
}

// 关闭动作详情模态框
function closeExerciseModal() {
    const modal = document.getElementById('exercise-modal');
    modal.classList.remove('show');
    
    // 恢复背景滚动
    document.body.style.overflow = '';
}

// 点击模态框外部关闭
window.onclick = function(event) {
    const exerciseModal = document.getElementById('exercise-modal');
    const editModal = document.getElementById('edit-exercise-modal');
    
    if (event.target == exerciseModal) {
        closeExerciseModal();
    }
    
    if (event.target == editModal) {
        closeEditExerciseModal();
    }
}

// 训练动作辅助函数
async function viewWorkout(workoutId) {
    // 切换到训练详情页面
    UI.updateActiveNav('workout-detail');
    UI.showContent('workout-detail');
    
    // 加载训练详情
    await loadWorkoutDetail(workoutId);
}

function duplicateWorkout(workoutId) {
    console.log('复制训练:', workoutId);
    // 实现训练复制逻辑
    alert('复制训练功能开发中');
}

async function deleteWorkout(workoutId) {
    if (confirm('确定要删除这个训练吗？')) {
        try {
            await API.deleteWorkout(workoutId);
            alert('训练已删除');
            await loadWorkouts();
        } catch (error) {
            alert('删除训练失败: ' + error.message);
        }
    }
}

async function loadWorkoutDetail(workoutId) {
    const container = document.getElementById('workout-detail-content');
    UI.showLoading('workout-detail-content');

    try {
        const response = await API.getWorkoutByID(workoutId);
        const workout = response.workout;

        if (!workout) {
            container.innerHTML = '<div class="empty-state"><h3>训练不存在</h3><p>该训练可能已被删除。</p></div>';
            return;
        }

        container.innerHTML = `
            <div class="workout-detail-header">
                <h3>${workout.name}</h3>
                <div class="workout-meta">
                    <span>日期: ${new Date(workout.date).toLocaleDateString()}</span>
                    <span>时长: ${workout.duration}分钟</span>
                    <span>评分: ${workout.rating} / 5</span>
                </div>
                ${workout.notes ? `<div class="workout-notes"><h4>备注</h4><p>${workout.notes}</p></div>` : ''}
            </div>
            
            <h4>训练动作详情</h4>
            ${workout.details && workout.details.length > 0 ? `
                <table class="data-table">
                    <thead>
                        <tr>
                            <th>动作名称</th>
                            <th>重量 (kg)</th>
                            <th>组数</th>
                            <th>次数</th>
                            <th>休息时间 (秒)</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${workout.details.map(detail => `
                            <tr>
                                <td>${detail.exercise.name}</td>
                                <td>${detail.weight}</td>
                                <td>${detail.sets}</td>
                                <td>${detail.reps.join(', ')}</td>
                                <td>${detail.rest_time}</td>
                            </tr>
                        `).join('')}
                    </tbody>
                </table>
            ` : '<div class="empty-state"><p>该训练没有动作详情。</p></div>'}
        `;
    } catch (error) {
        container.innerHTML = `<div class="empty-state"><h3>加载训练详情失败</h3><p>错误信息: ${error.message}</p></div>`;
        console.error('加载训练详情失败:', error);
    }
}

// 计划动作辅助函数




async function loadPlanDetail(planId) {
    const container = document.getElementById('plan-detail-content');
    UI.showLoading('plan-detail-content');

    try {
        const response = await API.getPlanByID(planId);
        const plan = response.plan;

        if (!plan) {
            container.innerHTML = '<div class="empty-state"><h3>计划不存在</h3><p>该计划可能已被删除。</p></div>';
            return;
        }

        container.innerHTML = `
            <div class="plan-detail-header">
                <h3>${plan.name}</h3>
                <p>${plan.description || '无描述'}</p>
                <div class="plan-meta">
                    <span>开始日期: ${new Date(plan.schedule.start_date).toLocaleDateString()}</span>
                    <span>结束日期: ${new Date(plan.schedule.end_date).toLocaleDateString()}</span>
                    <span>训练日: ${plan.schedule.workout_days.join(', ')}</span>
                    <span>休息日: ${plan.schedule.rest_days.join(', ')}</span>
                </div>
                
                <div class="plan-progress">
                    <h4>计划进度</h4>
                    <div class="progress-bar">
                        <div class="progress-fill" style="width: ${plan.progress || 0}%"></div>
                    </div>
                    <div class="progress-text">${plan.progress || 0}% 完成</div>
                </div>
            </div>
            
            <h4>计划动作详情</h4>
            ${plan.details && plan.details.length > 0 ? `
                <table class="data-table">
                    <thead>
                        <tr>
                            <th>训练日</th>
                            <th>动作名称</th>
                            <th>目标组数</th>
                            <th>目标次数</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${plan.details.map(detail => `
                            <tr>
                                <td>${detail.day_of_week}</td>
                                <td>${detail.exercise.name}</td>
                                <td>${detail.target_sets}</td>
                                <td>${detail.target_reps}</td>
                            </tr>
                        `).join('')}
                    </tbody>
                </table>
            ` : '<div class="empty-state"><p>该计划没有动作详情。</p></div>'}
            
            <h4>计划进度记录</h4>
            ${plan.progress && plan.progress.length > 0 ? `
                <table class="data-table">
                    <thead>
                        <tr>
                            <th>日期</th>
                            <th>训练日</th>
                            <th>状态</th>
                        </tr>
                    </thead>
                    <tbody>
                        ${plan.progress.map(progress => `
                            <tr>
                                <td>${new Date(progress.date).toLocaleDateString()}</td>
                                <td>${progress.day_of_week}</td>
                                <td>${progress.is_completed ? '已完成' : '未完成'}</td>
                            </tr>
                        `).join('')}
                    </tbody>
                </table>
            ` : '<div class="empty-state"><p>该计划没有进度记录。</p></div>'}
        `;
    } catch (error) {
        container.innerHTML = `<div class="empty-state"><h3>加载计划详情失败</h3><p>错误信息: ${error.message}</p></div>`;
        console.error('加载计划详情失败:', error);
    }
}

// DOM加载完成后初始化应用
if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', function() {
        console.log('=== app.js 中的 DOMContentLoaded 事件触发 ===');
        initApp();
    });
} else {
    console.log('=== app.js 直接调用 initApp ===');
    initApp();
}