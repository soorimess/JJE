#!/bin/sh
cat <<EOF > /usr/share/nginx/html/env.js
(function(w){w.__env=w.__env||{};w.__env.apiUrl="${API_URL:-/api}";})(window);
EOF

exec "$@"
