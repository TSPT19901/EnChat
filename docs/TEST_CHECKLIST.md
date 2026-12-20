# Classroom test checklist

1. Register two accounts with a display name, username, email and password. Save both recovery codes privately. Try a third username with a different capitalization of the first account's email. Registration should report that the email is already in use.
2. Sign in to the same account once by username and once by email. Change the email capitalization on the second sign-in.
3. Open two browser profiles. In the first profile, save the second user under **Find users** and open **Contacts**. Their label changes from **Offline** to **Online** when they open EnChat in the second profile.
4. Give the second user two EnChat tabs in their profile. Close one and exchange a message from the remaining tab. The first profile should still show **Online**. Close the remaining tab and watch for **Offline**.
5. Refresh the conversation and check Chats and history. On a narrow screen, use Inbox to return to the contact list.
6. Reset a password using the username and saved recovery code. Check the new password works with both login methods, the old session expires and the old code fails on reuse.
7. Sign in with a Push 5 account. Check its saved contacts. Restart the server and verify that conversation history is still readable.
8. For the encrypted-traffic demo, start HTTPS and capture the WSS session on loopback. Compare the network capture, database ciphertext and readable browser message.
