import http from 'k6/http';
import exec from 'k6/execution';

function randomString(length) {
    const chars = 'abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 ';
    let result = '';
    for (let i = 0; i < length; i++) {
        result += chars.charAt(Math.floor(Math.random() * chars.length));
    }
    return result;
}

function randomLength(minLength, maxLength) {
    return Math.random() * (maxLength - minLength) + minLength
}

export const options = {
    duration: '30s',
    iterations: 100000,
    vus: 1,
};

export default function() {
    const serverPort = __ENV.PORT || 10200;
    const serverAddress = `localhost:${serverPort}`;

    let length = randomLength(10, 1000);
    let randomContent = randomString(length);

    let body = JSON.stringify({
        message: {
            content: randomContent,
        },
    });
    const params = {
        headers: {
            'Content-Type': 'application/json',
        },
    };
    const result = http.post(`http://${serverAddress}/api/v1/message`, body, params);
    if (result.status !== 200) {
        exec.test.abort(`Request failed with status ${result.status}`);
    }

    if (__ITER % 10 === 0) {
        const result = http.get(`http://${serverAddress}/api/v1/filter/messages?regex=abcd`);
        if (result.status !== 200) {
            exec.test.abort(`Request failed with status ${result.status}`);
        }
    }

    if (__ITER % 20 === 0) {
        const result = http.get(`http://${serverAddress}/api/v1/count/words`);
        if (result.status !== 200) {
            exec.test.abort(`Request failed with status ${result.status}`);
        }
    }
}