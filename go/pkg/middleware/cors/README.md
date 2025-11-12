# cors pkg

Anthos Service Mesh 導入により [Envoy CORS Filter](https://www.envoyproxy.io/docs/envoy/latest/configuration/http/http_filters/cors_filter.html) が利用できる可能性があるため、そちらも併せて検討してください。

# YAML ファイルから読み込む方法

ConfigMap のような YAML ファイルから読み込むことでアプリケーションコードにベタ書きすることなく設定が可能です。

```yaml
---
- domain: sns
  includeSubdomain: true
  allowInsecure: true
- domain: sns.github.io
  includeSubdomain: true
  allowInsecure: true
```

のようなファイルを用意し、NewRules()でファイルパスを指定します。

```go
rules, err := NewRules(filepath)
if err != nil {
	return err
}
Middleware(rules)
```
