const HISTORY_KEY = 'hiposter_history';
const MAX_HISTORY = 100;

export function getHistory() {
    try {
        const data = localStorage.getItem(HISTORY_KEY);
        if (!data) return [];
        const history = JSON.parse(data);
        return history.sort((a, b) => b.timestamp - a.timestamp);
    } catch (e) {
        console.error('Failed to get history:', e);
        return [];
    }
}

export function saveToHistory(requestData) {
    try {
        const history = getHistory();
        const newItem = {
            id: Date.now().toString(),
            timestamp: Date.now(),
            method: requestData.method,
            url: requestData.url,
            bodyContent: requestData.bodyContent || '',
            contentType: requestData.contentType || 'application/none',
            headers: requestData.headers || [],
            params: requestData.params || []
        };
        
        history.unshift(newItem);
        
        if (history.length > MAX_HISTORY) {
            history.splice(MAX_HISTORY);
        }
        
        localStorage.setItem(HISTORY_KEY, JSON.stringify(history));
        return newItem;
    } catch (e) {
        console.error('Failed to save to history:', e);
        return null;
    }
}

export function updateHistoryItem(id, updatedData) {
    try {
        const history = getHistory();
        const index = history.findIndex(item => item.id === id);
        
        if (index !== -1) {
            history[index] = {
                ...history[index],
                ...updatedData,
                timestamp: Date.now()
            };
            localStorage.setItem(HISTORY_KEY, JSON.stringify(history));
            return history[index];
        }
        return null;
    } catch (e) {
        console.error('Failed to update history item:', e);
        return null;
    }
}

export function deleteHistoryItem(id) {
    try {
        const history = getHistory();
        const newHistory = history.filter(item => item.id !== id);
        localStorage.setItem(HISTORY_KEY, JSON.stringify(newHistory));
        return newHistory;
    } catch (e) {
        console.error('Failed to delete history item:', e);
        return null;
    }
}

export function clearAllHistory() {
    try {
        localStorage.removeItem(HISTORY_KEY);
        return [];
    } catch (e) {
        console.error('Failed to clear history:', e);
        return null;
    }
}
