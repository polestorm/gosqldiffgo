CREATE TABLE `Album` (
  `AlbumId` BIGINT NOT NULL AUTO_INCREMENT,
  `Title` VARCHAR(160) NOT NULL,
  `ArtistId` BIGINT NOT NULL,
  CONSTRAINT `PK_Album` PRIMARY KEY (`AlbumId`)
);
CREATE TABLE `Artist` (
  `ArtistId` BIGINT NOT NULL AUTO_INCREMENT,
  `Name` VARCHAR(120),
  CONSTRAINT `PK_Artist` PRIMARY KEY (`ArtistId`)
);
CREATE TABLE `Customer` (
  `CustomerId` BIGINT NOT NULL AUTO_INCREMENT,
  `FirstName` VARCHAR(40) NOT NULL,
  `LastName` VARCHAR(20) NOT NULL,
  `Company` VARCHAR(80),
  `Address` VARCHAR(70),
  `City` VARCHAR(40),
  `State` VARCHAR(40),
  `Country` VARCHAR(40),
  `PostalCode` VARCHAR(10),
  `Phone` VARCHAR(24),
  `Fax` VARCHAR(24),
  `Email` VARCHAR(60) NOT NULL,
  `SupportRepId` BIGINT,
  CONSTRAINT `PK_Customer` PRIMARY KEY (`CustomerId`)
);
CREATE TABLE `Employee` (
  `EmployeeId` BIGINT NOT NULL AUTO_INCREMENT,
  `LastName` VARCHAR(20) NOT NULL,
  `FirstName` VARCHAR(20) NOT NULL,
  `Title` VARCHAR(30),
  `ReportsTo` BIGINT,
  `BirthDate` DATETIME,
  `HireDate` DATETIME,
  `Address` VARCHAR(70),
  `City` VARCHAR(40),
  `State` VARCHAR(40),
  `Country` VARCHAR(40),
  `PostalCode` VARCHAR(10),
  `Phone` VARCHAR(24),
  `Fax` VARCHAR(24),
  `Email` VARCHAR(60),
  CONSTRAINT `PK_Employee` PRIMARY KEY (`EmployeeId`)
);
CREATE TABLE `Genre` (
  `GenreId` BIGINT NOT NULL AUTO_INCREMENT,
  `Name` VARCHAR(120),
  CONSTRAINT `PK_Genre` PRIMARY KEY (`GenreId`)
);
CREATE TABLE `Invoice` (
  `InvoiceId` BIGINT NOT NULL AUTO_INCREMENT,
  `CustomerId` BIGINT NOT NULL,
  `InvoiceDate` DATETIME NOT NULL,
  `BillingAddress` VARCHAR(70),
  `BillingCity` VARCHAR(40),
  `BillingState` VARCHAR(40),
  `BillingCountry` VARCHAR(40),
  `BillingPostalCode` VARCHAR(10),
  `Total` DECIMAL(10,2) NOT NULL,
  CONSTRAINT `PK_Invoice` PRIMARY KEY (`InvoiceId`)
);
CREATE TABLE `InvoiceLine` (
  `InvoiceLineId` BIGINT NOT NULL AUTO_INCREMENT,
  `InvoiceId` BIGINT NOT NULL,
  `TrackId` BIGINT NOT NULL,
  `UnitPrice` DECIMAL(10,2) NOT NULL,
  `Quantity` BIGINT NOT NULL,
  CONSTRAINT `PK_InvoiceLine` PRIMARY KEY (`InvoiceLineId`)
);
CREATE TABLE `MediaType` (
  `MediaTypeId` BIGINT NOT NULL AUTO_INCREMENT,
  `Name` VARCHAR(120),
  CONSTRAINT `PK_MediaType` PRIMARY KEY (`MediaTypeId`)
);
CREATE TABLE `Playlist` (
  `PlaylistId` BIGINT NOT NULL AUTO_INCREMENT,
  `Name` VARCHAR(120),
  CONSTRAINT `PK_Playlist` PRIMARY KEY (`PlaylistId`)
);
CREATE TABLE `PlaylistTrack` (
  `PlaylistId` BIGINT NOT NULL,
  `TrackId` BIGINT NOT NULL,
  CONSTRAINT `PK_PlaylistTrack` PRIMARY KEY (`PlaylistId`, `TrackId`)
);
CREATE TABLE `Track` (
  `TrackId` BIGINT NOT NULL AUTO_INCREMENT,
  `Name` VARCHAR(200) NOT NULL,
  `AlbumId` BIGINT,
  `MediaTypeId` BIGINT NOT NULL,
  `GenreId` BIGINT,
  `Composer` VARCHAR(220),
  `Milliseconds` BIGINT NOT NULL,
  `Bytes` BIGINT,
  `UnitPrice` DECIMAL(10,2) NOT NULL,
  CONSTRAINT `PK_Track` PRIMARY KEY (`TrackId`)
);
CREATE INDEX `IFK_AlbumArtistId` ON `Album` (`ArtistId`);
CREATE INDEX `IFK_CustomerSupportRepId` ON `Customer` (`SupportRepId`);
CREATE INDEX `IFK_EmployeeReportsTo` ON `Employee` (`ReportsTo`);
CREATE INDEX `IFK_InvoiceCustomerId` ON `Invoice` (`CustomerId`);
CREATE INDEX `IFK_InvoiceLineInvoiceId` ON `InvoiceLine` (`InvoiceId`);
CREATE INDEX `IFK_InvoiceLineTrackId` ON `InvoiceLine` (`TrackId`);
CREATE INDEX `IFK_PlaylistTrackPlaylistId` ON `PlaylistTrack` (`PlaylistId`);
CREATE INDEX `IFK_PlaylistTrackTrackId` ON `PlaylistTrack` (`TrackId`);
CREATE INDEX `IFK_TrackAlbumId` ON `Track` (`AlbumId`);
CREATE INDEX `IFK_TrackGenreId` ON `Track` (`GenreId`);
CREATE INDEX `IFK_TrackMediaTypeId` ON `Track` (`MediaTypeId`);
ALTER TABLE `Album` ADD FOREIGN KEY (`ArtistId`) REFERENCES `Artist` (`ArtistId`);
ALTER TABLE `Customer` ADD FOREIGN KEY (`SupportRepId`) REFERENCES `Employee` (`EmployeeId`);
ALTER TABLE `Employee` ADD FOREIGN KEY (`ReportsTo`) REFERENCES `Employee` (`EmployeeId`);
ALTER TABLE `Invoice` ADD FOREIGN KEY (`CustomerId`) REFERENCES `Customer` (`CustomerId`);
ALTER TABLE `InvoiceLine` ADD FOREIGN KEY (`InvoiceId`) REFERENCES `Invoice` (`InvoiceId`);
ALTER TABLE `InvoiceLine` ADD FOREIGN KEY (`TrackId`) REFERENCES `Track` (`TrackId`);
ALTER TABLE `PlaylistTrack` ADD FOREIGN KEY (`PlaylistId`) REFERENCES `Playlist` (`PlaylistId`);
ALTER TABLE `PlaylistTrack` ADD FOREIGN KEY (`TrackId`) REFERENCES `Track` (`TrackId`);
ALTER TABLE `Track` ADD FOREIGN KEY (`AlbumId`) REFERENCES `Album` (`AlbumId`);
ALTER TABLE `Track` ADD FOREIGN KEY (`GenreId`) REFERENCES `Genre` (`GenreId`);
ALTER TABLE `Track` ADD FOREIGN KEY (`MediaTypeId`) REFERENCES `MediaType` (`MediaTypeId`);
