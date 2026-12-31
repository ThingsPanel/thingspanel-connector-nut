import json,sys,time
from urllib.request import urlopen
from urllib.parse import urlencode
phase=sys.argv[1]
host=sys.argv[2]
for i in range(60):
    try:
        with urlopen('http://nut:9001/health',timeout=2) as r:
            if json.load(r)['serviceIdentifier']=='nut':break
    except OSError: time.sleep(.5)
else:raise RuntimeError('connector not ready')
v={'source_id':'synthetic-nut-site','host':host,'port':'3493'}
q=urlencode({'voucher':json.dumps(v),'page':1,'page_size':10})
with urlopen('http://nut:9001/api/v1/plugin/device/list?'+q,timeout=15) as r:
    obj=json.load(r)
if phase=='denied':
    assert obj.get('code')!=200 or obj.get('data',{}).get('total',0)==0
    print('PASS unauthorized network target rejected')
    sys.exit(0)
assert obj.get('code')==200, obj.get('code')
d=obj['data']
assert d['total']==(1 if phase=='stale' else 2), d
items=d.get('list',d.get('items',d.get('devices',[])))
assert isinstance(items,list) and len(items)==d['total'], list(d)
def normalize(x):
    pc=x.get('protocol_config',x.get('protocolConfig'))
    if isinstance(pc,str):pc=json.loads(pc)
    return pc['remote_id'],pc['device_number']
mapping=dict(normalize(x) for x in items)
assert set(mapping)==({'b'} if phase=='stale' else {'a','b'}), mapping
import pathlib
p=pathlib.Path('/lab/identity.json')
if phase=='ready':p.write_text(json.dumps(mapping))
else:
    original=json.loads(p.read_text())
    assert all(original.get(k)==v for k,v in mapping.items())
print('PASS',phase,'stable device identities/count',len(mapping))
