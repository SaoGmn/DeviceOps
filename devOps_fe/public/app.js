const logEl = document.getElementById("log");
const tokenStatus = document.getElementById("tokenStatus");

let accessToken = localStorage.getItem("access_token") || "";

function log(msg) {
  const now = new Date().toISOString();
  logEl.value = `[${now}] ${msg}\n` + logEl.value;
}

function baseUrl() {
  return document.getElementById("baseUrl").value.replace(/\/$/, "");
}

function updateTokenStatus() {
  const display = accessToken ? accessToken.slice(0, 16) + "..." : "(empty)";
  tokenStatus.textContent = `access_token: ${display}`;
}

async function requestJson(path, method, body) {
  const res = await fetch(baseUrl() + path, {
    method,
    headers: {
      "Content-Type": "application/json",
      "Authorization": accessToken ? `Bearer ${accessToken}` : "",
    },
    body: body ? JSON.stringify(body) : undefined,
    credentials: "include",
  });

  const rawText = await res.text();
  let data = null;
  try {
    data = rawText ? JSON.parse(rawText) : null;
  } catch {
    data = { raw: rawText };
  }
  return { res, data };
}

document.getElementById("btnRegister").addEventListener("click", async () => {
  const email = document.getElementById("regEmail").value.trim();
  const password = document.getElementById("regPassword").value;
  try {
    const { res, data } = await requestJson("/api/v1/auth/register", "POST", { email, password });
    log(`REGISTER ${res.status} ${JSON.stringify(data)}`);
  } catch (err) {
    log(`REGISTER error: ${err.message}`);
  }
});

document.getElementById("btnLogin").addEventListener("click", async () => {
  const email = document.getElementById("loginEmail").value.trim();
  const password = document.getElementById("loginPassword").value;
  try {
    const { res, data } = await requestJson("/api/v1/auth/login", "POST", { email, password });
    if (data && data.access_token) {
      accessToken = data.access_token;
      localStorage.setItem("access_token", accessToken);
    }
    log(`LOGIN ${res.status} ${JSON.stringify(data)}`);
    updateTokenStatus();
  } catch (err) {
    log(`LOGIN error: ${err.message}`);
  }
});

document.getElementById("btnRefresh").addEventListener("click", async () => {
  try {
    const { res, data } = await requestJson("/api/v1/auth/refresh", "POST");
    if (data && data.access_token) {
      accessToken = data.access_token;
      localStorage.setItem("access_token", accessToken);
    }
    log(`REFRESH ${res.status} ${JSON.stringify(data)}`);
    updateTokenStatus();
  } catch (err) {
    log(`REFRESH error: ${err.message}`);
  }
});

document.getElementById("btnProtected").addEventListener("click", async () => {
  const path = document.getElementById("protectedPath").value.trim();
  try {
    const { res, data } = await requestJson(path, "GET");
    log(`PROTECTED ${res.status} ${JSON.stringify(data)}`);
  } catch (err) {
    log(`PROTECTED error: ${err.message}`);
  }
});

document.getElementById("btnRaw").addEventListener("click", async () => {
  const method = document.getElementById("rawMethod").value;
  const path = document.getElementById("rawPath").value.trim();
  const bodyText = document.getElementById("rawBody").value.trim();
  let body = undefined;
  if (bodyText) {
    try {
      body = JSON.parse(bodyText);
    } catch (err) {
      log(`RAW error: invalid JSON body (${err.message})`);
      return;
    }
  }
  try {
    const { res, data } = await requestJson(path, method, body);
    log(`RAW ${res.status} ${JSON.stringify(data)}`);
  } catch (err) {
    log(`RAW error: ${err.message}`);
  }
});

updateTokenStatus();
