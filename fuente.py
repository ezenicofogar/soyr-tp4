import socket
import random
from hashlib import md5
from base64 import b64encode

host = "localhost"
port = 8080

userMsg = input("Ingrese mensaje: ")
hash = b64encode(md5(userMsg.encode()).digest())
message = userMsg + hash.decode()[:8] + "\0"
print(f"Enviando: [{message}]")

with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
    s.connect((host, port))

    while True:
        # PARA SIMULAR CANAL RUIDOSO
        if random.randint(0, 3) == 0:
            s.sendall(("-" + message).encode())
        else:
            s.sendall(message.encode())
        # FIN

        data = s.recv(1024).decode()

        print(f"Respuesta: {data}")

        if data == "ok" or data == "ok\0":
            break

    s.shutdown(socket.SHUT_WR)  # 🔒 Cierra el canal de escritura
