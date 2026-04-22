import { writable, derived } from 'svelte/store';
const STORAGE_KEY = 'hiposter_environments';
function createEnvironmentStore() {
 let environments = [];
 let currentEnvironmentId = null;
 try {
 const stored = localStorage.getItem(STORAGE_KEY);
 if (stored) {
 const data = JSON.parse(stored);
 environments = data.environments || [];
 currentEnvironmentId = data.currentEnvironmentId;
 }
 }
 catch (e) {
 console.error('Failed to load environments from localStorage:', e);
 }
 if (environments.length === 0) {
 environments = [
 {
 id: 'default',
 name: '默认环境',
 variables: [
 { id: 1, key: 'baseUrl', value: 'https://api.example.com' },
 { id: 2, key: 'token', value: 'your-api-token' }
 ]
 }
 ];
 currentEnvironmentId = 'default';
 }
 const { subscribe, set, update } = writable({
 environments,
 currentEnvironmentId
 });
 function saveToLocalStorage(envs, currentId) {
 try {
 localStorage.setItem(STORAGE_KEY, JSON.stringify({
 environments: envs,
 currentEnvironmentId: currentId
 }));
 }
 catch (e) {
 console.error('Failed to save environments to localStorage:', e);
 }
 }
 return {
 subscribe,
 selectEnvironment(id) {
 update(state => {
 const newState = { ...state, currentEnvironmentId: id };
 saveToLocalStorage(newState.environments, newState.currentEnvironmentId);
 return newState;
 });
 },
 addEnvironment(name) {
 update(state => {
 const id = 'env_' + Date.now();
 const newEnv = {
 id,
 name,
 variables: []
 };
 const newEnvironments = [...state.environments, newEnv];
 const newCurrentId = state.currentEnvironmentId || id;
 saveToLocalStorage(newEnvironments, newCurrentId);
 return {
 environments: newEnvironments,
 currentEnvironmentId: newCurrentId
 };
 });
 },
 updateEnvironment(id, name) {
 update(state => {
 const newEnvironments = state.environments.map(env => env.id === id ? { ...env, name } : env);
 saveToLocalStorage(newEnvironments, state.currentEnvironmentId);
 return {
 ...state,
 environments: newEnvironments
 };
 });
 },
 deleteEnvironment(id) {
 update(state => {
 if (state.environments.length <= 1) {
 return state;
 }
 const newEnvironments = state.environments.filter(env => env.id !== id);
 let newCurrentId = state.currentEnvironmentId;
 if (newCurrentId === id) {
 newCurrentId = newEnvironments[0]?.id || null;
 }
 saveToLocalStorage(newEnvironments, newCurrentId);
 return {
 environments: newEnvironments,
 currentEnvironmentId: newCurrentId
 };
 });
 },
 addVariable(environmentId) {
 update(state => {
 const newEnvironments = state.environments.map(env => {
 if (env.id === environmentId) {
 const maxId = env.variables.reduce((max, v) => Math.max(max, v.id || 0), 0);
 return {
 ...env,
 variables: [...env.variables, { id: maxId + 1, key: '', value: '' }]
 };
 }
 return env;
 });
 saveToLocalStorage(newEnvironments, state.currentEnvironmentId);
 return {
 ...state,
 environments: newEnvironments
 };
 });
 },
 updateVariable(environmentId, variableId, key, value) {
 update(state => {
 const newEnvironments = state.environments.map(env => {
 if (env.id === environmentId) {
 return {
 ...env,
 variables: env.variables.map(v => v.id === variableId ? { ...v, key, value } : v)
 };
 }
 return env;
 });
 saveToLocalStorage(newEnvironments, state.currentEnvironmentId);
 return {
 ...state,
 environments: newEnvironments
 };
 });
 },
 deleteVariable(environmentId, variableId) {
 update(state => {
 const newEnvironments = state.environments.map(env => {
 if (env.id === environmentId) {
 return {
 ...env,
 variables: env.variables.filter(v => v.id !== variableId)
 };
 }
 return env;
 });
 saveToLocalStorage(newEnvironments, state.currentEnvironmentId);
 return {
 ...state,
 environments: newEnvironments
 };
 });
 }
 };
}
export const environmentStore = createEnvironmentStore();
export const currentEnvironment = derived(environmentStore, $store => {
 return $store.environments.find(env => env.id === $store.currentEnvironmentId) || null;
});
export const currentVariables = derived(currentEnvironment, $current => {
 if (!$current)
 return {};
 const vars = {};
 for (const v of $current.variables) {
 if (v.key && v.key.trim()) {
 vars[v.key.trim()] = v.value;
 }
 }
 return vars;
});
export function replaceVariables(text, variables) {
 if (!text)
 return text;
 return text.replace(/\{\{(\w+)\}\}/g, (match, key) => {
 return variables.hasOwnProperty(key) ? variables[key] : match;
 });
}

