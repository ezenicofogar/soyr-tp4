package main

import (
	"crypto/md5"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

// readMessage lee un mensaje de una conexión de red hasta que encuentra un byte nulo (0).
// Elimina caracteres de control (menos de 32) excepto el nulo que actúa como terminador.
func readMessage(conn net.Conn) (string, error) {
	message := strings.Builder{}
	buffer := make([]byte, 8)
	for { // Lee el mensaje
		r, err := conn.Read(buffer)
		if err != nil && err != io.EOF {
			return "", err
		}
		if r != 0 {
			endOfMessage := false
			for i := 0; i < r; i++ {
				// Si encontramos un byte nulo, es el fin del mensaje.
				if buffer[i] == 0 {
					endOfMessage = true
					break
				}
				// Ignorar caracteres de control para evitar inyección.
				if buffer[i] < 32 {
					continue
				}
				message.WriteByte(buffer[i])
			}
			if endOfMessage {
				return message.String(), nil
			}
		}
	}
}

// checkCustomMD5 verifica la integridad de un mensaje comparando un hash MD5 personalizado.
// El mensaje esperado termina con los primeros 8 caracteres base64-encoded del hash MD5.
func checkCustomMD5(msg string) error {
	// Extraer el hash externo del final del mensaje.
	externalHash := msg[len(msg)-8:]
	// Calcular el hash MD5 de la parte del mensaje sin el hash.
	rawHash := md5.Sum([]byte(msg[:len(msg)-8]))
	// Codificar el hash MD5 local a Base64.
	localHash := base64.RawStdEncoding.EncodeToString(rawHash[:])
	// Comparar los hashes de forma segura.
	if subtle.ConstantTimeCompare([]byte(externalHash), []byte(localHash[:8])) != 1 {
		return errors.New("el hash no es válido")
	}
	return nil
}

// handle procesa una única conexión de cliente, leyendo y validando mensajes.
func handle(conn net.Conn) {
	logrus.Tracef("Nueva conexión desde: %s", conn.RemoteAddr().String())
	// Asegurar que la conexión se cierre cuando la función main termine.
	defer conn.Close()
	errorCount := 0
	for {
		// Leer el mensaje del cliente.
		msg, err := readMessage(conn)
		// Si hay un error al leer o el mensaje es demasiado corto para contener un hash.
		if err != nil || len(msg) < 8 {
			logrus.Error("Ocurrió un error al leer el mensaje")
			if err != nil {
				logrus.Tracef("Error details: %s", err.Error())
			}
			// Terminar la conexión.
			break
		}
		// Verificar la validez del hash MD5 en el mensaje.
		err = checkCustomMD5(msg)
		if err != nil {
			logrus.Errorf("El mensaje contiene un error: %s", err.Error())
			logrus.Tracef("Mensaje: %s", msg)
			// Enviar una respuesta de error al cliente.
			conn.Write([]byte(fmt.Sprint("error", "\000")))
			errorCount++
			// Volver a iterar para esperar el reenvio del mensaje.
			continue
		}
		// Enviar una respuesta de éxito al cliente.
		conn.Write([]byte("ok\000"))
		// Mostrar el mensaje recibido y el número de errores previos.
		logrus.Infof("Mensaje (%d errores): %s", errorCount, msg[:len(msg)-8])
		logrus.Debugf("Hash válido: %s", msg[len(msg)-8:])
		// Después de un mensaje válido, terminar la conexión.
		break
	}
	logrus.Tracef("Conexión finalizada: %s", conn.RemoteAddr().String())
}



//
// ENTRY POINT
//

func main() {
	// Configurar logrus para mostrar los detalles de la ejecución
	logrus.SetLevel(logrus.TraceLevel)

	// Obtener [host]

	var host string
	// Obtener los argumentos de la línea de comandos.
	args := os.Args
	if len(args) >= 2 { // Si se proporciona al menos un argumento...
		// Usar el primer argumento como dirección del host.
		host = args[1]
	} else {
		// Usar valor predeterminado.
		host = "localhost:8080"
	}

	// Escuchar en [host]

	// Iniciar un listener TCP en la dirección y puerto especificados.
	listener, err := net.Listen("tcp", host)
	if err != nil {
		// Si hay un error al iniciar el listener, el programa entra en pánico y se detiene.
		logrus.Fatalf("No se pudo inicializar el servidor %s", err.Error())
	}
	// Imprimir la dirección en la que el servidor está escuchando.
	logrus.Infoln("Escuchando en ", host)
	// Asegurar que el listener se cierre cuando la función main termine.
	defer listener.Close()

	// Esperar conexiones
	for {
		// Bloquear la ejecución hasta que se establece una nueva conexión de cliente.
		conn, err := listener.Accept()
		if err != nil {
			// Imprimir un error si no se puede aceptar la conexión.
			logrus.Errorf("Error al aceptar una nueva conexión: %s", err.Error())
			continue
		}

		// Si la conexión no se maneja en 5 segundos, se cerrará.
		conn.SetDeadline(time.Now().Add(time.Second * 5))

		// Lanzar la función handle() en una nueva goroutine para procesar la conexión de forma concurrente.
		// Esto permite que el servidor acepte múltiples conexiones simultáneas y las procese individualmente.
		go handle(conn)
	}
}
