/** Dutch translations of the messages the backend sends to clients (`detail` of a problem). */
const MESSAGES: Record<string, string> = {
  'a dependency is temporarily unavailable, try again later': 'Een onderdeel is tijdelijk niet beschikbaar. Probeer het later opnieuw.',
  'a company with this domain already exists': 'Er bestaat al een organisatie met dit e-maildomein.',
  'a user with this email address already exists': 'Er bestaat al een account met dit e-mailadres.',
  'an account with this email already exists': 'Er bestaat al een account met dit e-mailadres.',
  'a referenced resource does not exist': 'Een gekoppeld onderdeel bestaat niet (meer).',
  'built-in roles cannot be changed': 'Ingebouwde rollen kunnen niet worden gewijzigd.',
  'case has failed, start it again to retry': 'Deze casus is mislukt. Start hem opnieuw om het nog eens te proberen.',
  'case has no start question': 'Deze casus heeft nog geen vragen.',
  'case has not been started': 'Deze casus is nog niet gestart.',
  'case is already completed': 'Deze casus is al afgerond.',
  'certificate is still being generated': 'Het certificaat wordt nog aangemaakt. Probeer het zo opnieuw.',
  'choose at least one option': 'Kies minstens één antwoord.',
  'each resource can only be listed once per role': 'Elk onderdeel kan maar één keer per rol voorkomen.',
  'email address is not verified': 'Je e-mailadres is nog niet bevestigd. Kijk in je mailbox.',
  'email verification has expired or was used': 'Deze bevestigingslink is verlopen of al gebruikt.',
  'insufficient permissions': 'Je hebt geen rechten voor deze actie.',
  'invalid email or password': 'Onjuist e-mailadres of wachtwoord.',
  'invalid or expired email verification token': 'Deze bevestigingslink is ongeldig of verlopen.',
  'invalid or expired passkey challenge': 'De passkey-aanvraag is verlopen. Probeer het opnieuw.',
  'invalid or expired password reset token': 'Deze herstellink is ongeldig of verlopen.',
  'invalid or expired two-factor challenge': 'De inlogpoging is verlopen. Log opnieuw in.',
  'invalid passkey': 'Deze passkey wordt niet herkend.',
  'invalid password': 'Onjuist wachtwoord.',
  'invalid turnstile token': 'De beveiligingscontrole is mislukt. Probeer het opnieuw.',
  'invalid two-factor code': 'Onjuiste verificatiecode.',
  'no company is registered for this email domain': 'Er is geen organisatie geregistreerd voor dit e-maildomein.',
  'option does not belong to this question': 'Dit antwoord hoort niet bij deze vraag.',
  'password and password confirmation do not match': 'De wachtwoorden komen niet overeen.',
  'password reset has expired or was used': 'Deze herstellink is verlopen of al gebruikt.',
  'question is not the current question of this case': 'Deze vraag is al beantwoord. Ververs de pagina.',
  'remove your passkeys before disabling two-factor authentication':
    'Verwijder eerst je passkeys voordat je tweestapsverificatie uitschakelt.',
  'the current question must be a question of the case': 'De huidige vraag moet bij deze casus horen.',
  "the department must belong to the user's company": 'De afdeling moet bij de organisatie van de gebruiker horen.',
  'the logo must be an asset of the same company': 'Het logo moet bij dezelfde organisatie horen.',
  'the next question must be a question of the same case': 'De volgende vraag moet bij dezelfde casus horen.',
  'the role does not exist in this company': 'Deze rol bestaat niet binnen deze organisatie.',
  'the start question must be a question of this case': 'De startvraag moet bij deze casus horen.',
  'the uploaded file is empty': 'Het bestand is leeg.',
  'this passkey is already registered': 'Deze passkey is al geregistreerd.',
  'this question takes exactly one option': 'Bij deze vraag kun je maar één antwoord kiezen.',
  'token has been revoked': 'Je sessie is beëindigd. Log opnieuw in.',
  'two-factor authentication has not been set up': 'Tweestapsverificatie is nog niet ingesteld.',
  'two-factor authentication is already enabled': 'Tweestapsverificatie staat al aan.',
  'two-factor authentication is not enabled': 'Tweestapsverificatie staat niet aan.',
  'two-factor authentication must be enabled before adding a passkey':
    'Zet eerst tweestapsverificatie aan voordat je een passkey toevoegt.',
  'unsupported file type, upload a PNG, JPEG, GIF or WebP image':
    'Dit bestandstype wordt niet ondersteund. Kies een PNG-, JPEG-, GIF- of WebP-afbeelding.',
  'user is inactive': 'Dit account is gedeactiveerd.',
  "users can't move to another company": 'Gebruikers kunnen niet naar een andere organisatie verhuizen.',
  'you can only grant permissions you have yourself': 'Je kunt alleen rechten toekennen die je zelf hebt.',
};

export function translateErrorMessage(message: string): string | null {
  const known = MESSAGES[message];
  if (known) return known;

  if (message.startsWith('insufficient permissions')) return MESSAGES['insufficient permissions'];
  if (message.startsWith('the uploaded file is larger than')) return 'Het bestand is te groot (maximaal 10 MB).';
  if (message.endsWith(' not found')) return 'Niet gevonden.';
  if (message.endsWith(' already exists')) return 'Dit bestaat al.';

  return null;
}
