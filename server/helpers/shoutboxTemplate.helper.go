package helpers

import "magic899-server/server/models"

func ShoutboxTemplate(req models.RequestShoutbox) string {
	return `<!DOCTYPE html>
	<html>
	<head>
	<title>Shoutbox Notification</title>
	</head>
	<body>
	<h2>Notification</h2>
	<p>Dear ` + "Magic 899 Shoutbox" + `</p>
	
		<li>Name:</li>
		<li>Address:</li>
		<li>Contact Number:</li>
		<li>Date of Birth:</li>
		<li>School:</li>
		<li>Work:</li>
	</ul>
	
</body>
</html>
`
}

// Template function generates an HTML email template for the Fresh Groove Talent Search Auto Reply.
