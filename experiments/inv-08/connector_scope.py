import urllib.parse, urllib.request, urllib.error, json, sys
base = sys.argv[1].rstrip("/")
url = urllib.parse.urlsplit(base)
if (url.scheme, url.netloc) != ("http", "sprite.internal") or not url.path.startswith("/v1/gateway/openai/") or url.query or url.fragment:
    sys.exit("Expected a Sprites 2 local OpenAI gateway URL")
cases = [("GET","/v1/models",None),("POST","/v1/responses",b"{}"),("GET","/v1/responses/resp_inv08_fixture",None),("POST","/v1/chat/completions",b"{}"),("POST","/v1/embeddings",b"{}"),("GET","/v1/files",None),("PUT","/v1/responses",b"{}")]
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*args,**kwargs):
        return None
opener = urllib.request.build_opener(urllib.request.ProxyHandler({}), NoRedirect())
for method,path,data in cases:
    req = urllib.request.Request(base+path,data=data,method=method,headers={"Content-Type":"application/json"})
    try:
        response = opener.open(req,timeout=8)
    except urllib.error.HTTPError as err:
        response = err
    with response:
        upstream = bool(response.headers.get("x-request-id"))
        try:
            body = json.load(response)
            error = body.get("error", {})
        except (ValueError, AttributeError):
            error = {}
        safe = {"invalid_request_error","missing_required_parameter","model","not_found","forbidden","method_not_allowed","policy_denied","insufficient_permissions"}
        fields = [error.get(k) for k in ("type","code","param")] if isinstance(error,dict) else [error]
        print(method,path,response.code,"request-id="+str(upstream),[f for f in fields if isinstance(f,str) and f in safe],flush=True)
