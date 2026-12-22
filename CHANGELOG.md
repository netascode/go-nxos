## Unreleased

- Send `&`, `<` and `>` in request bodies as is instead of the `\u0026`, `\u003c` and `\u003e` escapes that `Body.Set` (SJSON) produces for strings that also contain a quote or backslash, as NX-API stores such escapes literally
- Fix `Client.Login` sending invalid JSON for usernames or passwords that contain a quote or backslash

## 0.6.1

- Retry requests rejected with "Frequent invocation of command" errors (e.g. MACsec status changes) after waiting at least 30 seconds

## 0.6.0

- Add `Client.Version()` to retrieve and cache the NX-OS software version of a device
- Add `Version` type with `ParseVersion`, `MustParseVersion`, `Compare` and `AtLeast` helpers to parse and compare NX-OS versions

## 0.5.2

- Add `AuthenticationError` type to distinguish authentication failures (HTTP 401/403) from network errors
- Rework `Login()` to make direct HTTP requests instead of using `Do()`, enabling fast-fail without retries

## 0.5.1

- Pretty-print JSON in HTTP request and response debug logs

## 0.5.0

- BREAKING CHANGE: `JsonRpc` now accepts `[]string` instead of `string` to support multiple commands in a single request

## 0.4.0

- BREAKING CHANGE: `NewClient` now returns `*Client` instead of `Client`
- Add mutex to `Authenticate` to prevent token refresh race conditions under concurrent use
- Increase `MaxIdleConnsPerHost` to 32 to improve connection reuse
- Enable TLS session ticket caching

## 0.3.3

- Honor proxy settings (`HTTP_PROXY`, `HTTPS_PROXY`, `NO_PROXY` environment variables)

## 0.3.2

- Remove unused debug output

## 0.3.1

- Add support for JSON-RPC requests

## 0.3.0

- Remove URL override functionality

## 0.2.5

- Fix issue with override URL and authentication

## 0.2.4

- Fix issue when applying an override URL and query parameters to the same request

## 0.2.3

- Add Body.Delete() method

## 0.2.2

- Add url override option

## 0.2.1

- Fix response debug and error message

## 0.2.0

- Suppress logging of sensitive payloads (authentication)
- Add retry mechanism

## 0.1.1

- Add PUT method

## 0.1.0

- Initial release
