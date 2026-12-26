import "./Folder.css";

const folderIcon =
  "https://api.iconify.design/material-symbols/folder.svg?color=%23d4a017";

function Folder(filename:string) {
  return (
    <div className="folder">
      <img src={folderIcon} alt="Folder" />
      <span>{filename}</span>
    </div>
  );
}

export default Folder;