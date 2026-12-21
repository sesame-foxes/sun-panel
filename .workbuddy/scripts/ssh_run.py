import sys
import paramiko

HOST = "192.168.31.1"
USER = "root"
PASSWORD = "password"

def main():
    cmd = sys.argv[1]
    client = paramiko.SSHClient()
    client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
    client.connect(HOST, username=USER, password=PASSWORD, timeout=10)
    stdin, stdout, stderr = client.exec_command(cmd, timeout=120)
    out = stdout.read().decode("utf-8", errors="replace")
    err = stderr.read().decode("utf-8", errors="replace")
    code = stdout.channel.recv_exit_status()
    if out:
        print(out)
    if err:
        print("=== STDERR ===")
        print(err)
    print(f"=== EXIT CODE: {code} ===")
    client.close()

if __name__ == "__main__":
    main()