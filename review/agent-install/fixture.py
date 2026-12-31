import socketserver
class Handler(socketserver.StreamRequestHandler):
    def handle(self):
        while True:
            line=self.rfile.readline(256)
            if not line: return
            cmd=line.decode('ascii').strip()
            print('SYNTHETIC_NUT_REQUEST',cmd,flush=True)
            if cmd=="LIST UPS":
                out='BEGIN LIST UPS\nUPS a "Synthetic A"\nUPS b "Synthetic B"\nEND LIST UPS\n'
            elif cmd=="LIST VAR a":
                if self.server.stale:
                    out='ERR DATA-STALE\n'
                else:
                    out='BEGIN LIST VAR a\nVAR a ups.status "OB LB"\nVAR a battery.charge "42"\nEND LIST VAR a\n'
            elif cmd=="LIST VAR b":
                out='BEGIN LIST VAR b\nVAR b ups.status "OL CHRG"\nVAR b battery.charge "0"\nEND LIST VAR b\n'
            else:
                out='ERR UNKNOWN-COMMAND\n'
            self.wfile.write(out.encode('ascii'))
class Server(socketserver.ThreadingTCPServer):
    allow_reuse_address=True
    daemon_threads=True
import sys
server=Server(('0.0.0.0',3493),Handler)
server.stale=sys.argv[1]=='stale'
server.serve_forever()
