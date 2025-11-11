package email

import (
	"fmt"
    "net/mail"
	"net/smtp"
	"gopkg.in/gomail.v2" // Importación de la librería gomail
)

const (
	SMTPHost = "smtp.tuserver.com" // REMPLAZAR CON EL SERVIDOR SMTP DE LA APP
	SMTPPort = 587                 // Puerto común para TLS (o 465 para SSL)
	Sender   = "tu_correo@ejemplo.com" // REMPLAZAR CON EL CORREO DE NUESTRA APP
	Password = "tu_contraseña_o_app_password" // REMPLAZAR CON LA APP PASSWORD O CONTRASEÑA DE LA CUENTA
)

func SendVerificationEmail(recipientEmail string, token string, emailType int) (error) {
	
	// CREACION DEL CORREO
	m := gomail.NewMessage()
	
	// SETEO DE LOS HEADERS DEL CORREO
	m.SetHeader("From", Sender)
	m.SetHeader("To", recipientEmail)

    // CREACION DEL CUERPO DEL CORREO EN FORMATO HTML
	switch emailType {
		case 1: // VERIFICACION DE CUENTA
			htmlBody = EmailRegistro(token)
			m.SetHeader("Subject", "¡Bienvenido a Darky! Confirma tu cuenta")
			break;
		case 2: // CAMBIO DE CORREO
			htmlBody = EmailCambioCorreo(token)
			m.SetHeader("Subject", "Solicitud de cambio de correo en Darky")
			break;
		case 3
			// RECUPERACION DE CONTRASEÑA
			htmlBody = EmailCambioPass(token)
			m.SetHeader("Subject", "Solicitud de cambio de constraseña en Darky")
			break;
		default:
			return fmt.Errorf("tipo de correo no soportado")
	}
    
	// AÑADIDO DEL CUERPO DEL CORREO EN FORMATO HTML
	m.SetBody("text/html", htmlBody)

	// Crea el dialer (gestor de conexión SMTP)
	d := gomail.NewDialer(SMTPHost, SMTPPort, Sender, Password)
	
    // GOMAIL YA MANEJA CONEXION SEGURA TLS AUTOMATICAMENTE

	// ENVIO DEL CORREO
	if err := d.DialAndSend(m); err != nil {
		// DEVOLUCION DE FALSE Y ERROR SI FALLA EL ENVIO
		return fmt.Errorf("error al enviar el correo: %w", err)
	}

	// DEVOLUCION DE TRUE SI EL ENVIO FUE EXITOSO
	return nil
}

func EmailRegistro(token string) string{
	return fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { font-family: Arial, sans-serif; background-color: #f4f4f4; margin: 0; padding: 0; }
				.container { max-width: 500px; margin: 20px auto; background-color: #ffffff; padding: 30px; border-radius: 8px; box-shadow: 0 0 15px rgba(0, 0, 0, 0.1); text-align: center; }
				.header { color: #333; }
				.content { padding: 20px 0; }
				.token-box { 
					background-color: #f0f8ff; /* Azul muy claro */
					color: #007bff; /* Azul primario */
					font-size: 28px; 
					font-weight: bold; 
					padding: 15px 30px; 
					border: 2px solid #007bff; 
					border-radius: 6px; 
					display: inline-block; 
					letter-spacing: 5px; /* Espaciado para mejorar legibilidad */
					margin: 20px 0;
				}
				.instruction { color: #555; font-size: 16px; margin-bottom: 25px; }
				.warning { font-size: 0.9em; color: #cc0000; margin-top: 20px; }
			</style>
		</head>
		<body>
			<div class="container">
				<h2 class="header">🔑 Darky - Código de Verificación de Cuenta</h2>
				<div class="content">
					<p class="instruction">Introduce el siguiente código de 6 dígitos en darky:</p>
					
					<div class="token-box">%s</div>
					
					<p class="warning"><strong>No compartas este código con nadie.</strong></p>
                    <p class="warning"><strong>No respondas a este correo.</strong></p>
				</div>
			</div>
		</body>
		</html>
	`, token)
}

func EmailCambioCorreo(token string) string{
	return fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { font-family: Arial, sans-serif; background-color: #f4f4f4; margin: 0; padding: 0; }
				.container { max-width: 500px; margin: 20px auto; background-color: #ffffff; padding: 30px; border-radius: 8px; box-shadow: 0 0 15px rgba(0, 0, 0, 0.1); text-align: center; }
				.header { color: #333; }
				.content { padding: 20px 0; }
				.token-box { 
					background-color: #f0f8ff; /* Azul muy claro */
					color: #007bff; /* Azul primario */
					font-size: 28px; 
					font-weight: bold; 
					padding: 15px 30px; 
					border: 2px solid #007bff; 
					border-radius: 6px; 
					display: inline-block; 
					letter-spacing: 5px; /* Espaciado para mejorar legibilidad */
					margin: 20px 0;
				}
				.instruction { color: #555; font-size: 16px; margin-bottom: 25px; }
				.warning { font-size: 0.9em; color: #cc0000; margin-top: 20px; }
			</style>
		</head>
		<body>
			<div class="container">
				<h2 class="header">🔑 Darky - Código de Verificación de Cambio de Correo</h2>
				<div class="content">
					<p class="instruction">Introduce el siguiente código de 6 dígitos en darky:</p>
					
					<div class="token-box">%s</div>
					
					<p class="warning"><strong>No compartas este código con nadie.</strong></p>
                    <p class="warning"><strong>No respondas a este correo.</strong></p>
					<p class="warning"><strong>Si no solicitaste este cambio, ignora este correo.</strong></p>
				</div>
			</div>
		</body>
		</html>
	`, token)
}

func EmailCambioPass(token string) string{
	return fmt.Sprintf(`
		<!DOCTYPE html>
		<html>
		<head>
			<style>
				body { font-family: Arial, sans-serif; background-color: #f4f4f4; margin: 0; padding: 0; }
				.container { max-width: 500px; margin: 20px auto; background-color: #ffffff; padding: 30px; border-radius: 8px; box-shadow: 0 0 15px rgba(0, 0, 0, 0.1); text-align: center; }
				.header { color: #333; }
				.content { padding: 20px 0; }
				.token-box { 
					background-color: #f0f8ff; /* Azul muy claro */
					color: #007bff; /* Azul primario */
					font-size: 28px; 
					font-weight: bold; 
					padding: 15px 30px; 
					border: 2px solid #007bff; 
					border-radius: 6px; 
					display: inline-block; 
					letter-spacing: 5px; /* Espaciado para mejorar legibilidad */
					margin: 20px 0;
				}
				.instruction { color: #555; font-size: 16px; margin-bottom: 25px; }
				.warning { font-size: 0.9em; color: #cc0000; margin-top: 20px; }
			</style>
		</head>
		<body>
			<div class="container">
				<h2 class="header">🔑 Darky - Código de Verificación de Cambio de Contraseña</h2>
				<div class="content">
					<p class="instruction">Introduce el siguiente código de 6 dígitos en darky:</p>
					
					<div class="token-box">%s</div>
					
					<p class="warning"><strong>No compartas este código con nadie.</strong></p>
                    <p class="warning"><strong>No respondas a este correo.</strong></p>
					<p class="warning"><strong>Si no solicitaste este cambio, ignora este correo.</strong></p>
				</div>
			</div>
		</body>
		</html>
	`, token)
}