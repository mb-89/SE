# The temporary vault goes in one step

- **Different:** `frame.Build` removes its temporary folder with `RemoveAll` of the files door. Before, it kept a list of what it wrote, and removed each file and each folder from the deepest up.
- **The harm it prevents:** a page leaves files behind in the temp folder.
- **The one rule:** the folder has a random name that only this page uses, so all in it goes.
- **What is lost:** nothing. A file that obs itself left in that folder goes now too; before, it kept the folder there.
- **For whom:** nobody notices it. The door checks the owner and refuses a folder of the project, as it did for each file.
- **Back:** revert the commit "Pages: the frame says each thing once".
