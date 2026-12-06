// The languages the UI is built in. Keep in step with constants.UI_LANGUAGES on the server and
// the build script in package.json (a Go test checks both).

// LANGUAGES are the language codes a user can pick in the settings.
export const LANGUAGES = ['en', 'ja'];

// LanguageName returns a language's name in that language, such as "English" for en, so a
// user can find their own language whatever language the page is in.
export const LanguageName = (code: string): string => new Intl.DisplayNames([code], {type: 'language'}).of(code) ?? code;
