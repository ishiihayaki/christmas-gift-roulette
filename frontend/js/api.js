// 更新要求は自動再送しない。応答が途切れたら呼び出し元がGETで確認する。
export async function request(method = 'GET', path = '', body) {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), 8000)
  try {
    const response = await fetch('/api/session' + path, {
      method,
      cache: 'no-store',
      signal: controller.signal,
      headers: body ? {
        'Content-Type': 'application/json'
      } : {},
      body: JSON.stringify(body)
    })
    const data = await response.json()
    if (!response.ok) throw Object.assign(new Error(data.error.message), {
      code: data.error.code,
      status: response.status
    })
    if (!['IDLE', 'READY', 'RESULT_CONFIRMED', 'COMPLETED'].includes(data.status)) throw new Error('状態を確認できません。')
    return data
  } finally {
    clearTimeout(timer)
  }
}
