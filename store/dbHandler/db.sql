CREATE TABLE Categories
(
  Category_ID   INTEGER NOT NULL,
  Category_Text VARCHAR(500) NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Category_ID AUTOINCREMENT),
  CHECK (length(Category_Text) <= 500)
);

CREATE TABLE Comment_Likes
(
  Comment_Like_ID INTEGER NOT NULL,
  Comment_Like    BOOL    NULL    ,
  Post_ID         INTEGER NOT NULL,
  User_ID         INTEGER NOT NULL,
  Comment_ID      INTEGER NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Comment_Like_ID AUTOINCREMENT),
  FOREIGN KEY (Post_ID) REFERENCES Posts (Post_ID),
  FOREIGN KEY (User_ID) REFERENCES Users (User_ID),
  FOREIGN KEY (Comment_ID) REFERENCES Comments (Comment_ID),
  CONSTRAINT unique_user_post_comment UNIQUE (User_ID, Post_ID, Comment_ID)
);

CREATE TABLE Comments
(
  Comment_ID   INTEGER NOT NULL,
  Comment_Text VARCHAR(1000) NOT NULL,
  Post_ID      INTEGER NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Comment_ID AUTOINCREMENT),
  FOREIGN KEY (Post_ID) REFERENCES Posts (Post_ID),
  CHECK (length(Comment_Text) <= 1000)
);

CREATE TABLE Images
(
  Image_ID        INTEGER NOT NULL,
  Image_Reference INTEGER NOT NULL,
  Image_Data      BLOB    NOT NULL,
  Image_Filename  VARCHAR(255) NOT NULL,
  Image_Mimetype  VARCHAR(100) NOT NULL,
  Image_Width     VARCHAR(50) NULL    ,
  Image_Height    INTEGER NULL    ,
  Image_Size      INTEGER NULL    ,
  Usage_Type_ID   INTEGER NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Image_ID AUTOINCREMENT),
  FOREIGN KEY (Usage_Type_ID) REFERENCES Usage_Types (Usage_Type_ID),
  CHECK (length(Image_Filename) <= 255),
  CHECK (length(Image_Mimetype) <= 100)
);

CREATE TABLE Notification_Types
(
  Notification_Type_ID   INTEGER NOT NULL,
  Notification_Type_Text VARCHAR(500) NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Notification_Type_ID AUTOINCREMENT),
  CHECK (length(Notification_Type_Text) <= 500)
);

CREATE TABLE Notifications
(
  Notification_ID        INTEGER NOT NULL,
  Notification_Reference INTEGER NOT NULL,
  Notification_Text      VARCHAR(1000) NOT NULL,
  User_ID                INTEGER NOT NULL,
  Notification_Type_ID   INTEGER NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Notification_ID AUTOINCREMENT),
  FOREIGN KEY (User_ID) REFERENCES Users (User_ID),
  FOREIGN KEY (Notification_Type_ID) REFERENCES Notification_Types (Notification_Type_ID),
  CHECK (length(Notification_Text) <= 1000)
);

CREATE TABLE Post_Categories
(
  Post_Category_ID INTEGER NOT NULL,
  Post_ID          INTEGER NOT NULL,
  Category_ID      INTEGER NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Post_Category_ID AUTOINCREMENT),
  FOREIGN KEY (Post_ID) REFERENCES Posts (Post_ID),
  FOREIGN KEY (Category_ID) REFERENCES Categories (Category_ID)
);

CREATE TABLE Post_Likes
(
  Post_Like_ID INTEGER NOT NULL,
  Post_Like    BOOL    NULL    ,
  User_ID      INTEGER NOT NULL,
  Post_ID      INTEGER NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Post_Like_ID AUTOINCREMENT),
  FOREIGN KEY (User_ID) REFERENCES Users (User_ID),
  FOREIGN KEY (Post_ID) REFERENCES Posts (Post_ID),
  CONSTRAINT unique_user_post UNIQUE (User_ID, Post_ID)
);

CREATE TABLE Posts
(
  Post_ID   INTEGER NOT NULL,
  Post_Text VARCHAR(2000) NULL,
  User_ID   INTEGER NOT NULL,
  Image_ID  INTEGER NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Post_ID AUTOINCREMENT),
  FOREIGN KEY (User_ID) REFERENCES Users (User_ID),
  FOREIGN KEY (Image_ID) REFERENCES Images (Image_ID),
  CHECK (length(Post_Text) <= 2000)
);

CREATE TABLE Sessions
(
  Session_ID    TEXT   NOT NULL,
  Expiry_Time  DATETIME NOT NULL,
  User_ID       INTEGER   NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Session_ID),
  FOREIGN KEY (User_ID) REFERENCES Users (User_ID)
);

CREATE TABLE Usage_Types
(
  Usage_Type_ID      INTEGER  NOT NULL,
  Usage_Type_Text    VARCHAR(500)  NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (Usage_Type_ID AUTOINCREMENT),
  CHECK (length(Usage_Type_Text) <= 500)
);

CREATE TABLE User_Roles
(
  User_Role_ID   INTEGER NOT NULL,
  User_Role_Text VARCHAR(500) NOT NULL,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (User_Role_ID AUTOINCREMENT),
  CHECK (length(User_Role_Text) <= 500)
);

CREATE TABLE Users
(
  User_ID       INTEGER NOT NULL,
  User_Name     VARCHAR(255) NOT NULL UNIQUE,
  Password      BLOB    NOT NULL,
  Email         VARCHAR(255) NOT NULL UNIQUE,
  First_Name    VARCHAR(255) NOT NULL,
  Last_Name     VARCHAR(255) NOT NULL,
  Date_Of_Birth DATE    NOT NULL,
  User_Role_ID  INTEGER NOT NULL DEFAULT 3,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  Last_Updated_By_ID INTEGER  NOT NULL,
  Last_Updated_Time  DATETIME NOT NULL,
  Is_Active          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (User_ID AUTOINCREMENT),
  FOREIGN KEY (User_Role_ID) REFERENCES User_Roles (User_Role_ID)
);

-- Creating Defualt Categories
INSERT INTO Categories (Category_Text, Created_By_ID, Creation_Time, Last_Updated_By_ID, Last_Updated_Time)
VALUES 
('General', 1, CURRENT_TIMESTAMP, 1, CURRENT_TIMESTAMP),
('Gaming', 1, CURRENT_TIMESTAMP, 1, CURRENT_TIMESTAMP),
('Sport', 1, CURRENT_TIMESTAMP, 1, CURRENT_TIMESTAMP);




CREATE TABLE Chats
(
  ChatID         INTEGER NOT NULL,
  SenderID       INTEGER NOT NULL,
  ReceiverID     INTEGER NOT NULL,
  MessageText    VARCHAR(2000) NOT NULL,
  Sent_Time       DATETIME NOT NULL,
  Is_Read         BOOL NOT NULL DEFAULT FALSE,
  Created_By_ID      INTEGER  NOT NULL,
  Creation_Time      DATETIME NOT NULL,
  IsOnline          BOOL     NOT NULL DEFAULT TRUE,
  PRIMARY KEY (ChatID AUTOINCREMENT),
  FOREIGN KEY (SenderID) REFERENCES Users (User_ID),
  FOREIGN KEY (ReceiverID) REFERENCES Users (User_ID),
  CHECK (length(MessageText) <= 2000)
);