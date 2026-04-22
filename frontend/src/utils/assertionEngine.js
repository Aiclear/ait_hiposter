export function executeAssertion(assertion, response) {
    const result = {
        id: assertion.id,
        passed: false,
        message: "",
        error: "",
    };

    if (!assertion.enabled) {
        result.passed = true;
        result.message = "断言已禁用";
        return result;
    }

    if (!assertion.expression || assertion.expression.trim() === "") {
        result.passed = true;
        result.message = "断言表达式为空";
        return result;
    }

    try {
        const responseData = buildResponseData(response);
        const passed = evaluateExpression(assertion.expression, responseData);

        result.passed = passed;
        if (passed) {
            result.message = `断言通过: ${assertion.expression}`;
        } else {
            result.message = `断言失败: ${assertion.expression}`;
            result.error = buildDebugInfo(assertion.expression, responseData);
        }
    } catch (e) {
        result.passed = false;
        result.error = `执行错误: ${e.message}`;
        result.message = "断言执行出错";
    }

    return result;
}

function buildResponseData(response) {
    const data = {
        status: response.statusCode,
        statusText: response.httpStatus,
        headers: {},
        json: null,
        body: response.bodyContent,
    };

    if (response.headers) {
        response.headers.forEach((h) => {
            data.headers[h.key] = h.value;
        });
    }

    if (response.bodyContent && response.contentType) {
        if (response.contentType.startsWith("application/json")) {
            try {
                data.json = JSON.parse(response.bodyContent);
            } catch (e) {
                data.json = null;
            }
        }
    }

    return data;
}

function evaluateExpression(expression, responseData) {
    const safeExpression = sanitizeExpression(expression);

    const context = {
        response: responseData,
        res: responseData,
        r: responseData,
    };

    const contextKeys = Object.keys(context);
    const contextValues = contextKeys.map((k) => context[k]);

    const func = new Function(...contextKeys, `return ${safeExpression}`);

    try {
        const result = func(...contextValues);
        return Boolean(result);
    } catch (e) {
        throw new Error(`表达式执行失败: ${e.message}`);
    }
}

function sanitizeExpression(expression) {
    const dangerousPatterns = [
        /eval\s*\(/g,
        /Function\s*\(/g,
        /new\s+Function/g,
        /\bwindow\b/g,
        /\bdocument\b/g,
        /\blocation\b/g,
        /\bnavigator\b/g,
        /\bimport\b/g,
        /\brequire\b/g,
        /\bmodule\b/g,
        /\bprocess\b/g,
        /\bglobal\b/g,
        /\b__dirname\b/g,
        /\b__filename\b/g,
    ];

    let sanitized = expression;
    for (const pattern of dangerousPatterns) {
        if (pattern.test(sanitized)) {
            throw new Error(`检测到不安全的表达式模式: ${pattern}`);
        }
    }

    return sanitized;
}

function buildDebugInfo(expression, responseData) {
    const info = [];

    info.push("当前响应数据:");
    info.push(`  状态码: ${responseData.status}`);
    info.push(`  状态文本: ${responseData.statusText}`);

    if (responseData.json !== null) {
        info.push(`  JSON数据: ${JSON.stringify(responseData.json, null, 2)}`);
    } else {
        info.push(`  响应体: ${responseData.body}`);
    }

    if (responseData.headers && Object.keys(responseData.headers).length > 0) {
        info.push("  响应头:");
        for (const [key, value] of Object.entries(responseData.headers)) {
            info.push(`    ${key}: ${value}`);
        }
    }

    return info.join("\n");
}

export function executeAllAssertions(assertions, response) {
    const results = [];
    let allPassed = true;

    for (const assertion of assertions) {
        const result = executeAssertion(assertion, response);
        results.push(result);

        if (assertion.enabled && !result.passed) {
            allPassed = false;
        }
    }

    return {
        results,
        allPassed,
        passedCount: results.filter((r) => r.passed).length,
        failedCount: results.filter((r) => !r.passed).length,
        totalCount: results.length,
    };
}

export const STORAGE_KEY = "hiposter_assertions";

export function saveAssertions(url, assertions) {
    try {
        const stored = JSON.parse(localStorage.getItem(STORAGE_KEY) || "{}");
        stored[url] = {
            assertions,
            timestamp: Date.now(),
        };
        localStorage.setItem(STORAGE_KEY, JSON.stringify(stored));
        return true;
    } catch (e) {
        console.error("保存断言失败:", e);
        return false;
    }
}

export function loadAssertions(url) {
    try {
        const stored = JSON.parse(localStorage.getItem(STORAGE_KEY) || "{}");
        const data = stored[url];
        if (data && data.assertions) {
            return data.assertions;
        }
        return [];
    } catch (e) {
        console.error("加载断言失败:", e);
        return [];
    }
}

export function clearAssertions(url) {
    try {
        const stored = JSON.parse(localStorage.getItem(STORAGE_KEY) || "{}");
        if (stored[url]) {
            delete stored[url];
            localStorage.setItem(STORAGE_KEY, JSON.stringify(stored));
        }
        return true;
    } catch (e) {
        console.error("清除断言失败:", e);
        return false;
    }
}
