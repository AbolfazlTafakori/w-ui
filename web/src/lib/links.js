// The longest text whose code a phone still resolves, as the customer's page
// has it (subPageQRLimit): a post-quantum Reality link runs past it.
const QR_LIMIT = 1500

// scannable reports whether a configuration is one link an app takes from the
// camera: a single line with a scheme. An inbound with extra fronts gives a
// link a line, and no app reads several from one code.
export function scannable(body) {
  const text = (body || '').trim()
  return text.length <= QR_LIMIT && /^[a-z][a-z0-9+.-]*:\/\/\S+$/i.test(text)
}
