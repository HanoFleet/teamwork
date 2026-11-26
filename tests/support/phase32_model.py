"""Isolated synthetic OpenAI-shaped gateway; no credentials or request logging."""
import collections,json,time
from http.server import ThreadingHTTPServer,BaseHTTPRequestHandler
calls=collections.Counter()
class Handler(BaseHTTPRequestHandler):
 def log_message(self,*args):pass
 def do_GET(self):
  data=json.dumps(dict(calls)).encode();self.send_response(200);self.end_headers();self.wfile.write(data)
 def do_POST(self):
  req=json.loads(self.rfile.read(int(self.headers['Content-Length'])))
  user=json.loads(req['messages'][-1]['content']);q=user['question'];calls[q]+=1
  if q=='model-unreachable':self.send_response(503);self.end_headers();return
  if q=='model-timeout':time.sleep(3)
  content=json.dumps({'hint_ids':['h1']})
  if q=='model-answer':content=json.dumps({'hint_ids':['h1'],'answer':'x=2'})
  if q=='model-unknown':content=json.dumps({'hint_ids':['unknown']})
  if q=='model-free':content='x=2'
  if q=='model-empty':content=json.dumps({'hint_ids':[]})
  data=json.dumps({'choices':[{'message':{'content':content}}]}).encode()
  try:self.send_response(200);self.end_headers();self.wfile.write(data)
  except (BrokenPipeError,ConnectionResetError):pass
ThreadingHTTPServer(('0.0.0.0',8081),Handler).serve_forever()
