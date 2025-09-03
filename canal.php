<?php
error_reporting(E_ALL);

// --- Configuración del Canal ---
$source_listen_ip = '127.0.0.1'; // IP donde el canal escuchará a la fuente
$source_listen_port = 8000;    // Puerto donde el canal escuchará a la fuente

$dest_ip = '127.0.0.1';         // IP del destinatario
$dest_port = 8001;              // Puerto del destinatario

/**
 * Añade "ruido" a un mensaje, cambiando aleatoriamente algunos caracteres.
 * El caracter nulo ('\0') al final del mensaje se preserva sin cambios.
 * Los caracteres cambiados serán un ASCII imprimible aleatorio (32-126).
 *
 * @param string $message El mensaje original recibido de la fuente.
 * @return string El mensaje con ruido.
 */
function addNoise(string $message): string
{
    $len = strlen($message);
    $effective_len = $len;

    // Si el mensaje termina en '\0', lo excluimos de la aplicación de ruido.
    if ($len > 0 && $message[$len - 1] === "\0") {
        $effective_len--;
    }

    $noisy_message = $message;
    for ($i = 0; $i < $effective_len; $i++) {
        // Aproximadamente un 10% de probabilidad de cambiar un caracter
        if (mt_rand(0, 9) === 0) {
            // Genera un caracter ASCII imprimible aleatorio (códigos 32 a 126)
            // Esto asegura que nunca se generará un '\0' (código 0).
            $new_char_code = mt_rand(32, 126);
            $noisy_message[$i] = chr($new_char_code);
        }
    }
    return $noisy_message;
}

// --- 1. Crear el socket del servidor para escuchar a la fuente ---
$source_server_socket = socket_create(AF_INET, SOCK_STREAM, SOL_TCP);
if ($source_server_socket === false) {
    die("Error al crear socket de servidor: " . socket_strerror(socket_last_error()) . "\n");
}

// Permite reutilizar la dirección del puerto, útil para reinicios rápidos
socket_set_option($source_server_socket, SOL_SOCKET, SO_REUSEADDR, 1);

if (socket_bind($source_server_socket, $source_listen_ip, $source_listen_port) === false) {
    die("Error al enlazar socket de servidor: " . socket_strerror(socket_last_error()) . "\n");
}

if (socket_listen($source_server_socket, 5) === false) { // 5 conexiones pendientes máximas
    die("Error al escuchar en socket de servidor: " . socket_strerror(socket_last_error()) . "\n");
}

echo "Canal escuchando conexiones de la fuente en $source_listen_ip:$source_listen_port...\n";

// --- Bucle principal para aceptar nuevas conexiones de la fuente ---
while (true) {
    // 2. Aceptar una conexión de la fuente
    $source_client_socket = socket_accept($source_server_socket);
    if ($source_client_socket === false) {
        echo "Error al aceptar conexión de la fuente: " . socket_strerror(socket_last_error()) . "\n";
        continue;
    }
    echo "\nFuente conectada. Iniciando sesión de comunicación...\n";

    // 3. Conectarse al destinatario
    $dest_socket = socket_create(AF_INET, SOCK_STREAM, SOL_TCP);
    if ($dest_socket === false) {
        echo "Error al crear socket para el destinatario: " . socket_strerror(socket_last_error()) . "\n";
        socket_close($source_client_socket);
        continue;
    }
    echo "Conectando al destinatario en $dest_ip:$dest_port...\n";
    if (socket_connect($dest_socket, $dest_ip, $dest_port) === false) {
        echo "Error al conectar con el destinatario: " . socket_strerror(socket_last_error()) . "\n";
        socket_close($source_client_socket);
        socket_close($dest_socket);
        continue;
    }
    echo "Conectado al destinatario.\n";

    // --- Manejo de UN mensaje por sesión (según "cada mensaje en una conexión individual") ---

    $full_message = '';
    echo "Esperando mensaje de la fuente (terminado en '\\0')...\n";

    // Leer de la fuente hasta encontrar el caracter nulo '\0'
    while (strpos($full_message, "\0") === false) {
        // Leer en fragmentos de 1KB para mayor eficiencia.
        $buffer = socket_read($source_client_socket, 1024, PHP_BINARY_READ);
        if ($buffer === false || $buffer === '') {
            echo "La fuente se desconectó o hubo un error de lectura antes del terminador.\n";
            $full_message = false; // Indicar fallo en la lectura
            break;
        }
        $full_message .= $buffer;

        // Protección contra mensajes excesivamente largos sin terminador.
        if (strlen($full_message) > 4096) { // Límite de 4KB para el mensaje
            echo "Mensaje de la fuente demasiado largo sin terminador, abortando sesión.\n";
            $full_message = false;
            break;
        }
    }

    if ($full_message === false) {
        echo "Sesión abortada debido a error de lectura o mensaje malformado de la fuente.\n";
        socket_close($dest_socket);
        socket_close($source_client_socket);
        continue; // Volver a aceptar nuevas conexiones de la fuente
    }

    // Extraer el mensaje incluyendo el '\0' y descartar cualquier dato extra si se leyó más
    $null_pos = strpos($full_message, "\0");
    if ($null_pos !== false) {
        $full_message = substr($full_message, 0, $null_pos + 1);
    } else {
        // Esto no debería ocurrir si el bucle terminó correctamente, pero como seguridad:
        echo "Error interno: el terminador no se encontró después de la lectura. Abortando sesión.\n";
        $full_message = false;
    }

    if ($full_message === false) {
        socket_close($dest_socket);
        socket_close($source_client_socket);
        continue;
    }

    echo "Mensaje recibido de la fuente: " . json_encode($full_message) . " (longitud: " . strlen($full_message) . " bytes)\n";

    // Aplicar ruido al mensaje
    $noisy_message = addNoise($full_message);
    echo "Mensaje enviado al destinatario (con ruido): " . json_encode($noisy_message) . " (longitud: " . strlen($noisy_message) . " bytes)\n";

    // Enviar el mensaje con ruido al destinatario
    if (socket_write($dest_socket, $noisy_message, strlen($noisy_message)) === false) {
        echo "Error al escribir al destinatario: " . socket_strerror(socket_last_error()) . "\n";
        socket_close($dest_socket);
        socket_close($source_client_socket);
        continue;
    }

    // Leer la respuesta del destinatario
    // Asumimos que el destinatario envía "ok" o un mensaje de error y luego
    // posiblemente cierra su conexión o envía un mensaje corto y completo.
    // Un sistema más robusto usaría select() o timeouts para evitar bloqueos indefinidos.
    echo "Esperando respuesta del destinatario...\n";
    $dest_response = socket_read($dest_socket, 2048, PHP_BINARY_READ); // Leer hasta 2KB
    if ($dest_response === false) {
        echo "Error al leer del destinatario: " . socket_strerror(socket_last_error($dest_socket)) . "\n";
        $dest_response = "ERROR: Fallo al leer del destinatario";
    } elseif ($dest_response === '') {
        echo "El destinatario cerró la conexión sin enviar una respuesta.\n";
        $dest_response = "ERROR: No hay respuesta del destinatario (conexión cerrada)";
    }
    echo "Respuesta recibida del destinatario: " . json_encode($dest_response) . "\n";

    // Enviar la respuesta del destinatario de vuelta a la fuente
    if (socket_write($source_client_socket, $dest_response, strlen($dest_response)) === false) {
        echo "Error al escribir la respuesta a la fuente: " . socket_strerror(socket_last_error()) . "\n";
    }
    echo "Respuesta enviada a la fuente. Sesión completada.\n";

    // --- 4. Cerrar las conexiones para esta sesión ---
    socket_close($dest_socket);
    socket_close($source_client_socket);
    echo "Conexiones cerradas.\n";
}

// Este código solo se alcanzaría si el bucle `while(true)` se rompe,
// lo cual no ocurrirá en una operación normal de este canal.
socket_close($source_server_socket);
?>