-- note: MySQL ends the transaction at every statement that changes the schema: when a statement fails, the ones before it stay applied

-- destructive change.table-drop note: 3 columns
DROP TABLE `note`;
