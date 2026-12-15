package auth

type Permission uint8

const (
	AccessAccount Permission = iota + 1 // Consultas y acciones sobre la propia cuenta.
	Administer                          // Usuarios, auditoría, configuración, dispositivos, enlaces y borrado de WhatsApp.
	TestConnectivity
	ResolveAlerts
	ManageTickets
	ManageAllWhatsApp
	ViewRESTCONFUsername
)

// Can evalúa exclusivamente el rol activo de la sesión.
func Can(role string, permission Permission) bool {
	switch permission {
	case AccessAccount:
		return ValidRole(role)
	case Administer, ViewRESTCONFUsername:
		return role == Admin
	case TestConnectivity, ResolveAlerts, ManageTickets, ManageAllWhatsApp:
		return role == Admin || role == Operator
	default:
		return false
	}
}
