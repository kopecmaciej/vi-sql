BEGIN
  DBMS_APPLICATION_INFO.SET_MODULE(module_name => :module, action_name => NULL);
  DBMS_APPLICATION_INFO.SET_CLIENT_INFO(:client_info);
  DBMS_SESSION.SET_IDENTIFIER(:client_identifier);
END;
