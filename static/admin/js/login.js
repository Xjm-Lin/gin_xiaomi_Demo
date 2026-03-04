$(function(){
    loginApp.init();
})

var loginApp={
    init:function(){
        this.getCaptcha()
        this.captchaImageChage()
    },
    //请求/admin/captcha路由获取对应的验证码id和图片
    getCaptcha:function(){
        $.get("/admin/captcha?t="+Math.random(),function(response){
            console.log(response)
            $("#captchaId").val(response.captchaId)
            $("#captchaImg").attr("src",response.captImage)
        })
    },
    //点击图片更换验证码,点击之后再次执行生成验证码的函数
    captchaImageChage:function(){
        var that=this;
        $("#captchaImg").click(function(){
            //再次执行一次上面的方法
            that.getCaptcha()
        })
    }
}