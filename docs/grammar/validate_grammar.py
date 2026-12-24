import re,pathlib,collections
import sys
s=pathlib.Path(sys.argv[1] if len(sys.argv)>1 else 'folang.iso.ebnf').read_text()
tokens=[];i=0;line=1
while i<len(s):
 if s[i].isspace():line+=s[i]=='\n';i+=1;continue
 if s.startswith('(*',i):
  j=s.find('*)',i+2)
  if j<0:raise Exception('unclosed comment '+str(line))
  line+=s[i:j+2].count('\n');i=j+2;continue
 if s[i] in "\"'":
  q=s[i];j=i+1
  while j<len(s) and s[j]!=q:j+=1
  if j==len(s):raise Exception('unclosed terminal '+str(line))
  tokens.append(('TERM',s[i:j+1],line));line+=s[i:j+1].count('\n');i=j+1;continue
 if s[i]=='?':
  j=s.find('?',i+1)
  if j<0:raise Exception('unclosed special '+str(line))
  tokens.append(('SPECIAL',s[i:j+1],line));line+=s[i:j+1].count('\n');i=j+1;continue
 if s[i] in '=,;|[]{}()-':
  tokens.append((s[i],s[i],line));i+=1;continue
 if s[i].isalpha() and s[i].isascii():
  m=re.match(r'[A-Za-z][A-Za-z0-9 ]*',s[i:]);v=m.group().rstrip()
  tokens.append(('NAME',v,line));i+=len(m.group());continue
 raise Exception('unexpected %r line %d'%(s[i:i+15],line))
# parser
k=0;defs=[];used=[]
def expect(t):
 global k
 if k>=len(tokens) or tokens[k][0]!=t:raise Exception('expect %s got %s'%(t,tokens[k] if k<len(tokens) else 'EOF'))
 x=tokens[k];k+=1;return x

def sequence(stop):
 global k
 if k<len(tokens) and tokens[k][0] in stop:return
 factor(stop)
 while k<len(tokens) and tokens[k][0]==',':
  expect(',');factor(stop)

def factor(stop):
 global k
 if k>=len(tokens):raise Exception('unexpected EOF')
 t,v,ln=tokens[k];k+=1
 if t=='NAME':used.append((v,ln));return
 if t in ('TERM','SPECIAL'):return
 if t in ('[','{','('):
  content({ '[':']','{':'}','(':')'}[t]);expect({'[':']','{':'}','(':')'}[t]);return
 raise Exception('bad factor %s'%((t,v,ln),))
def content(close):
 global k
 sequence({close,'|'})
 while k<len(tokens) and tokens[k][0]=='|':
  expect('|');sequence({close,'|'})
while k<len(tokens):
 n=expect('NAME');defs.append(n)
 expect('=');content(';');expect(';')
c=collections.Counter(x[1] for x in defs)
print('Definitions',len(defs),'unique',len(c),'duplicates',[(a,n) for a,n in c.items() if n>1]);missing=collections.defaultdict(list)
for v,ln in used:
 if v not in c:missing[v].append(ln)
print('Undefined',dict(missing));print('tokens',len(tokens))
