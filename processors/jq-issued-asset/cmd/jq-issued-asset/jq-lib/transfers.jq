module {"description": "Filters for Nebu token transfer records"};

def issued_asset($code; $issuer):
  select(
    ._schema == "nebu.token_transfer.v1"
    and .transfer.assetCode == $code
    and .transfer.assetIssuer == $issuer
  );
