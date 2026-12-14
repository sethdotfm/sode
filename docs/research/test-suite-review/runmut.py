import subprocess,sys,json,re,os,time
sys.path.insert(0,os.path.dirname(__file__))
from mutations import M
W='/tmp/claude-0/s/542049352787/scratchpad/mymut'
only=sys.argv[1:] 
res=[]
def run(args,timeout=900):
    t=time.time()
    p=subprocess.run(args,cwd=W,capture_output=True,text=True,timeout=timeout)
    return p, time.time()-t
for mid,f,old,new,pkg,guard in M:
    if only and mid.split()[0] not in only: continue
    path=os.path.join(W,f); src=open(path).read()
    n=src.count(old)
    if n!=1: res.append({'id':mid,'err':f'old text found {n}x'}); print(mid,'SKIP',n,flush=True); continue
    open(path,'w').write(src.replace(old,new))
    try:
        p,_=run(['go','vet',pkg.replace('./internal/app','./internal/app')]) if False else (None,0)
        p,dt=run(['go','test','-short','-count=1','-run',guard,pkg])
        named_fail = p.returncode!=0
        nruns=len(re.findall(r'^(ok|FAIL|---)',p.stdout,re.M))
        build_err = 'build failed' in p.stdout or '[setup failed]' in p.stdout
        p2,dt2=run(['go','test','-short','-count=1','-json',pkg])
        fails=set()
        for l in p2.stdout.splitlines():
            try:e=json.loads(l)
            except:continue
            if e.get('Action')=='fail' and e.get('Test') and '/' not in e['Test']: fails.add(e['Test'])
        r={'id':mid,'named_regex':guard,'named_failed':named_fail,'build_err':build_err,'named_out':p.stdout[-600:],'pkg_failed':sorted(fails),'pkg_rc':p2.returncode}
        res.append(r)
        print(mid,'named_failed=',named_fail,'pkg_fails=',len(fails),sorted(fails)[:8],flush=True)
    finally:
        open(path,'w').write(src)
json.dump(res,open('/tmp/claude-0/s/542049352787/scratchpad/mutres_%d.json'%os.getpid(),'w'),indent=1)
