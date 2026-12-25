// The public pages Google's sign-in screen links to.
import { pageHTML } from "./http.ts";

export const home = () =>
  pageHTML(
    200,
    "Vigil",
    `<p>Vigil records what you did in every slot of the day, and whether you used the time consciously.</p>
     <p><a href="https://github.com/shrsv/vigil">About and download</a> · <a href="/privacy">Privacy</a></p>
     <p>This is its sync server. Signing in is by invitation.</p>`,
  );

export const privacy = () =>
  pageHTML(
    200,
    "Vigil privacy",
    `<p><b>What is collected.</b> When you sign in: your email address, name and the address of your profile picture from Google, and the name of your computer.
     When you sync: the text, answers and times of your entries, and your Vigil settings. Nothing else, no analytics and no advertising.</p>
     <p><b>Who sees it.</b> Vigil shows your entries only to you. The person who runs this server controls its database
     and is technically able to read what is stored there. Data is stored with Cloudflare. It is not sold or shared.</p>
     <p><b>Deleting it.</b> In Vigil, Settings, Data, "Delete data in the cloud" removes your entries, their old
     versions and your settings. To have the account removed too, ask the person who invited you.</p>
     <p><b>Contact.</b> <a href="https://github.com/shrsv/vigil/issues">github.com/shrsv/vigil/issues</a> (do not post
     personal data there).</p>`,
  );
