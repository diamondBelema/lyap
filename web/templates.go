package web

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>lyap</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: monospace; background: #1a1a1a; color: #e0e0e0; padding: 2rem; }
        h1 { font-size: 1.5rem; margin-bottom: 1rem; }
        .note { padding: 0.5rem 0; border-bottom: 1px solid #333; }
        .note:hover { background: #222; }
        .note .title { font-weight: bold; }
        .note .tags { color: #888; font-size: 0.9rem; }
        a { color: #8be9fd; text-decoration: none; }
        a:hover { text-decoration: underline; }
    </style>
    <script src="https://cdn.jsdelivr.net/npm/datastar@1.0.0-beta.1/dist/datastar.js"></script>
</head>
<body>
    <h1>lyap</h1>
    <div id="notes" data-signals-foo="1">
        <p>loading...</p>
    </div>
</body>
</html>`

const recallHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>lyap — recall</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: monospace; background: #1a1a1a; color: #e0e0e0; padding: 2rem; }
        h1 { font-size: 1.5rem; margin-bottom: 1rem; }
        input { background: #222; border: 1px solid #444; color: #e0e0e0; padding: 0.5rem; font-family: monospace; width: 100%; max-width: 400px; }
        .result { padding: 0.5rem 0; border-bottom: 1px solid #333; }
        .result .score { color: #888; }
        .result .title { font-weight: bold; }
        a { color: #8be9fd; text-decoration: none; }
        a:hover { text-decoration: underline; }
    </style>
    <script src="https://cdn.jsdelivr.net/npm/datastar@1.0.0-beta.1/dist/datastar.js"></script>
</head>
<body>
    <h1>lyap — recall</h1>
    <input type="text" 
           placeholder="recall notes..." 
           data-signals-query=""
           data-on-input="$$get('/api/recall?q='+$query)">
    <div id="results"></div>
</body>
</html>`
