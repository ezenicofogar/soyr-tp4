Sistemas Operativos y Redes

# TP4: Comunicación entre procesos

## Protocolo de comunicación

- *Algoritmo*: MD5

### Fuente

- Debe enviar cada mensaje en una conexion individual.
- Debe terminar los mensajes con el caracter **0**.
- Debe concatenar los primeros 8 caracteres del hash **MD5** en codificacion *base64*.
    ```
    Mensaje:            "💻 la pc"
    MD5 -> base64:      "5Q+ZuRLzScmq7xZ6SLVf1w=="
    Resultado:
     mensaje    +     hash     +  finDelMensaje
    "💻 la pc"  +  "5Q+ZuRLz"  +  "\0"
    ```
- Debe esperar la respuesta "ok". Cualquier otra respuesta es un mensaje de error y se debe volver a enviar el mensaje.

### Canal Ruidoso

- Debe cambiar caracteres solo en los mensajes que van desde la fuente hacia el destinatario, **no al revés**.
- No puede cambiar el caracter **0**, ni agregar un caracter **0**, ya que este caracter simboliza el final de un mensaje.

### Destinatario

- Debe responder con "ok" si el hash del mensaje es válido.
- Debe responder con un mensaje de error (cualquiera) para solicitar el reenvío.
