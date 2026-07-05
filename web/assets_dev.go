//go:build !embedweb

package web

import "io/fs"

// Assets returns (nil, false) in dev builds where the dashboard isn't embedded.
// Run the web app separately with `npm run dev` (it proxies /api to the server).
func Assets() (fs.FS, bool) { return nil, false }
